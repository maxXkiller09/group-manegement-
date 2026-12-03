package chats

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/divkix/Alita_Robot/alita/db"
	"github.com/divkix/Alita_Robot/alita/db/cache"
	"github.com/divkix/Alita_Robot/alita/db/models"
)

var (
	ErrChatMigrationSourceNotFound = errors.New("source chat not found")
	ErrChatMigrationTargetExists   = errors.New("target chat ID already has data")
	ErrChatMigrationConflict       = errors.New("chat ID migration conflicts with an existing mapping")
)

type chatIDMigration struct {
	OldChatID  int64     `gorm:"column:old_chat_id;primaryKey"`
	NewChatID  int64     `gorm:"column:new_chat_id;uniqueIndex;not null"`
	MigratedAt time.Time `gorm:"column:migrated_at;not null"`
}

func (chatIDMigration) TableName() string { return "chat_id_migrations" }

type chatIDColumnRule struct {
	column       string
	checkTarget  bool
	updateSource bool
}

// These columns are chat references, not independent chat records. The
// conflict rule deliberately remains fail-closed for owning chat_id rows only.
var chatIDReferenceRules = []chatIDColumnRule{
	{column: "log_chat_id", updateSource: true},
	{column: "log_channel_id", updateSource: true},
	{column: "admin_chat_id", updateSource: true},
	{column: "user_chat_id", updateSource: true},
}

// MigrateChatID moves every chat-scoped row from a Telegram basic-group ID to
// its supergroup ID. The old chats row is retained and marked inactive.
func MigrateChatID(oldID, newID int64, newTitle string) error {
	if db.DB == nil {
		return errors.New("database not initialized")
	}
	if err := validateChatIDMigration(oldID, newID); err != nil {
		return err
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		return migrateChatIDTx(tx, oldID, newID, newTitle)
	})
	if err != nil {
		return err
	}

	invalidateMigratedChatCaches(oldID)
	invalidateMigratedChatCaches(newID)
	return nil
}

func validateChatIDMigration(oldID, newID int64) error {
	if oldID >= 0 || newID >= 0 || oldID == newID {
		return fmt.Errorf("invalid Telegram chat migration %d -> %d", oldID, newID)
	}
	return nil
}

func migrateChatIDTx(tx *gorm.DB, oldID, newID int64, newTitle string) error {
	oldChat, err := lockMigrationSource(tx, oldID)
	if err != nil {
		return err
	}
	done, err := checkExistingMigration(tx, oldID, newID, newTitle)
	if err != nil || done {
		return err
	}
	if err := ensureMigrationTargetAbsent(tx, newID); err != nil {
		return err
	}

	tables, err := tx.Migrator().GetTables()
	if err != nil {
		return fmt.Errorf("list database tables for chat migration: %w", err)
	}
	chatTables, err := findChatScopedTables(tx, tables, newID)
	if err != nil {
		return err
	}

	now := time.Now()
	if err := createMigratedChat(tx, oldChat, oldID, newID, newTitle, now); err != nil {
		return err
	}
	if err := moveChatScopedRows(tx, chatTables, oldID, newID); err != nil {
		return err
	}
	if err := moveChatReferenceColumns(tx, tables, oldID, newID); err != nil {
		return err
	}
	if err := markMigrationSourceInactive(tx, oldID, now); err != nil {
		return err
	}
	return tx.Create(&chatIDMigration{OldChatID: oldID, NewChatID: newID, MigratedAt: now}).Error
}

func lockMigrationSource(tx *gorm.DB, oldID int64) (models.Chat, error) {
	var oldChat models.Chat
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("chat_id = ?", oldID).First(&oldChat).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return oldChat, ErrChatMigrationSourceNotFound
	}
	return oldChat, err
}

func checkExistingMigration(tx *gorm.DB, oldID, newID int64, newTitle string) (bool, error) {
	var prior chatIDMigration
	err := tx.Where("old_chat_id = ?", oldID).First(&prior).Error
	if err == nil {
		if prior.NewChatID != newID {
			return false, ErrChatMigrationConflict
		}
		if newTitle == "" {
			return true, nil
		}
		err = tx.Model(&models.Chat{}).Where("chat_id = ?", newID).
			Updates(map[string]any{"chat_name": newTitle, "is_inactive": false, "updated_at": time.Now()}).Error
		return true, err
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}

	var mapped chatIDMigration
	err = tx.Where("new_chat_id = ?", newID).First(&mapped).Error
	if err == nil {
		return false, ErrChatMigrationConflict
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	return false, nil
}

func ensureMigrationTargetAbsent(tx *gorm.DB, newID int64) error {
	var target models.Chat
	err := tx.Where("chat_id = ?", newID).First(&target).Error
	if err == nil {
		return fmt.Errorf("%w: chats", ErrChatMigrationTargetExists)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

func findChatScopedTables(tx *gorm.DB, tables []string, newID int64) ([]string, error) {
	chatTables := make([]string, 0, len(tables))
	for _, table := range tables {
		if table == "chats" || table == "channels" || table == "chat_id_migrations" ||
			!tx.Migrator().HasColumn(table, "chat_id") {
			continue
		}
		if err := checkChatTableTargetEmpty(tx, table, newID); err != nil {
			return nil, err
		}
		chatTables = append(chatTables, table)
	}
	return chatTables, nil
}

func checkChatTableTargetEmpty(tx *gorm.DB, table string, newID int64) error {
	var count int64
	if err := tx.Table(table).Where("chat_id = ?", newID).Count(&count).Error; err != nil {
		return fmt.Errorf("check target ID in %s: %w", table, err)
	}
	if count != 0 {
		return fmt.Errorf("%w: %s", ErrChatMigrationTargetExists, table)
	}
	return nil
}

func createMigratedChat(tx *gorm.DB, oldChat models.Chat, oldID, newID int64, newTitle string, now time.Time) error {
	title := oldChat.ChatName
	if newTitle != "" {
		title = newTitle
	}
	newChat := models.Chat{
		ChatId:       newID,
		ChatName:     title,
		Language:     oldChat.Language,
		Users:        append(models.Int64Array(nil), oldChat.Users...),
		IsInactive:   false,
		LastActivity: now,
		CreatedAt:    oldChat.CreatedAt,
		UpdatedAt:    now,
	}
	if err := tx.Create(&newChat).Error; err != nil {
		return fmt.Errorf("create migrated chat row: %w", err)
	}
	return nil
}

func moveChatScopedRows(tx *gorm.DB, tables []string, oldID, newID int64) error {
	for _, table := range tables {
		if err := tx.Table(table).Where("chat_id = ?", oldID).Update("chat_id", newID).Error; err != nil {
			return fmt.Errorf("move chat_id references in %s: %w", table, err)
		}
	}
	return nil
}

func moveChatReferenceColumns(tx *gorm.DB, tables []string, oldID, newID int64) error {
	for _, rule := range chatIDReferenceRules {
		if !rule.updateSource {
			continue
		}
		for _, table := range tables {
			if table == "chats" || table == "channels" || table == "chat_id_migrations" ||
				!tx.Migrator().HasColumn(table, rule.column) {
				continue
			}
			if err := updateChatReference(tx, table, rule.column, oldID, newID); err != nil {
				return err
			}
		}
	}
	return nil
}

func updateChatReference(tx *gorm.DB, table, column string, oldID, newID int64) error {
	if err := tx.Table(table).Where(column+" = ?", oldID).Update(column, newID).Error; err != nil {
		return fmt.Errorf("move %s references in %s: %w", column, table, err)
	}
	return nil
}

func markMigrationSourceInactive(tx *gorm.DB, oldID int64, now time.Time) error {
	if err := tx.Model(&models.Chat{}).Where("chat_id = ?", oldID).
		Updates(map[string]any{"is_inactive": true, "updated_at": now}).Error; err != nil {
		return fmt.Errorf("mark old chat inactive: %w", err)
	}
	return nil
}

func invalidateMigratedChatCaches(chatID int64) {
	for _, key := range []string{
		"chat", "chat_users", "filters", "greetings", "locks_map", "warn_settings",
		"admin_settings", "antiflood", "antiraid", "approvals", "bans", "blacklists",
		"captcha_settings", "disable", "notes", "notes_settings", "pins", "rules",
		"report_settings", "reactions", "federation", "log_channel", "ai_spam",
		"spam_db", "digest", "chat_timezone", "probation", "recurring",
		"night_mode", "spam_filter", "ephemeral",
	} {
		cache.DeleteCache(cache.CacheKey(key, chatID))
	}
}
