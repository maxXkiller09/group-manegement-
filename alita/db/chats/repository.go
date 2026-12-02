package chats

import (
	"errors"
	"fmt"
	"slices"
	"time"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/divkix/Alita_Robot/alita/db"
	"github.com/divkix/Alita_Robot/alita/db/cache"
	"github.com/divkix/Alita_Robot/alita/db/models"
	"github.com/divkix/Alita_Robot/alita/utils/constants"
)

// chatTouchInterval throttles last_activity refreshes: an active, unrenamed
// chat is rewritten at most once per interval. It is shared with the
// in-process throttle in modules/users.go.
const chatTouchInterval = constants.ChatUpdateInterval

func GetChatSettings(chatId int64) (chatSrc *models.Chat) {
	chat, err := GetChatBasicInfoCached(chatId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Chat{}
		}
		log.Errorf("[Database] GetChatSettings: %v - %d", err, chatId)
		return &models.Chat{}
	}
	return chat
}

func EnsureChatInDb(chatId int64, chatName string) error {
	chatUpdate := &models.Chat{
		ChatId:   chatId,
		ChatName: chatName,
	}
	onConflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "chat_id"}},
		DoNothing: true,
	}
	if chatName != "" {
		onConflict.DoNothing = false
		onConflict.DoUpdates = clause.AssignmentColumns([]string{"chat_name", "updated_at"})
	}
	err := db.DB.Clauses(onConflict).Create(chatUpdate).Error
	if err != nil {
		log.Errorf("[Database] EnsureChatInDb: %v", err)
		return fmt.Errorf("failed to ensure chat %d in database: %w", chatId, err)
	}
	cache.DeleteCache(cache.CacheKey("chat", chatId))
	cache.DeleteCache(cache.CacheKey("chat_users", chatId))
	return nil
}

// EnsureChatForBotJoin inserts a chat only when Telegram first adds the bot.
// The created flag lets lifecycle defaults apply once without overwriting settings
// when the bot is re-added to an existing group.
func EnsureChatForBotJoin(chatID int64, chatName string) (created bool, err error) {
	chat := &models.Chat{ChatId: chatID, ChatName: chatName}
	result := db.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "chat_id"}},
		DoNothing: true,
	}).Create(chat)
	if result.Error != nil {
		log.Errorf("[Database] EnsureChatForBotJoin failed for chat %d: %v", chatID, result.Error)
		return false, fmt.Errorf("failed to ensure bot-joined chat %d: %w", chatID, result.Error)
	}
	created = result.RowsAffected > 0
	if created {
		cache.DeleteCache(cache.CacheKey("chat", chatID))
		cache.DeleteCache(cache.CacheKey("chat_users", chatID))
	}
	return created, nil
}

// TouchChat records activity in a chat: it creates the row if missing, and
// otherwise refreshes last_activity, clears is_inactive and stores a new title.
// An active, unrenamed chat touched within chatTouchInterval is left alone.
func TouchChat(chatId int64, chatname string) error {
	now := time.Now()

	columns := []string{"is_inactive", "last_activity", "updated_at"}
	if chatname != "" {
		columns = append(columns, "chat_name")
	}
	chat := &models.Chat{
		ChatId:       chatId,
		ChatName:     chatname,
		IsInactive:   false,
		LastActivity: now,
	}
	touch := "chats.last_activity < ? OR chats.is_inactive"
	if chatname != "" {
		touch += " OR coalesce(chats.chat_name, '') <> excluded.chat_name"
	}

	upsert := db.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "chat_id"}},
		DoUpdates: clause.AssignmentColumns(columns),
		Where: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: touch, Vars: []any{now.Add(-chatTouchInterval)}},
		}},
	}).Create(chat)
	if upsert.Error != nil {
		log.Errorf("[Database] TouchChat upsert failed for chat %d: %v", chatId, upsert.Error)
		return upsert.Error
	}
	if upsert.RowsAffected > 0 {
		cache.DeleteCache(cache.CacheKey("chat", chatId))
	}
	log.Debugf("[Database] TouchChat: %d", chatId)
	return nil
}

// MarkChatInactive records that the bot has left or been removed from a chat.
// It is an idempotent upsert so removal is persisted even when no message was
// observed before the lifecycle update.
func MarkChatInactive(chatId int64, chatName string) error {
	now := time.Now()
	updates := map[string]any{
		"is_inactive": true,
		"updated_at":  now,
	}
	if chatName != "" {
		updates["chat_name"] = chatName
	}
	chat := &models.Chat{ChatId: chatId, ChatName: chatName, IsInactive: true}
	if err := db.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "chat_id"}},
		DoUpdates: clause.Assignments(updates),
	}).Create(chat).Error; err != nil {
		log.Errorf("[Database] MarkChatInactive failed for chat %d: %v", chatId, err)
		return fmt.Errorf("failed to mark chat %d inactive: %w", chatId, err)
	}
	cache.DeleteCache(cache.CacheKey("chat", chatId))
	cache.DeleteCache(cache.CacheKey("chat_users", chatId))
	return nil
}

// AddChatMember appends userid to the chat's users list if it is not there
// yet. A row lock keeps the read/append/write atomic on PostgreSQL, while the
// ORM serializer keeps the operation portable to the SQLite test backend.
func AddChatMember(chatId, userid int64) error {
	changed := false
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		var chat models.Chat
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("users").
			Where("chat_id = ?", chatId).
			First(&chat).Error; err != nil {
			return err
		}

		if slices.Contains(chat.Users, userid) {
			return nil
		}
		chat.Users = append(chat.Users, userid)
		if err := tx.Model(&models.Chat{}).
			Where("chat_id = ?", chatId).
			Update("users", chat.Users).Error; err != nil {
			return err
		}
		changed = true
		return nil
	})
	if err != nil {
		log.Errorf("[Database] AddChatMember append failed for chat %d user %d: %v", chatId, userid, err)
		return err
	}
	if changed {
		cache.DeleteCache(cache.CacheKey("chat_users", chatId))
	}

	log.Debugf("[Database] AddChatMember: %d %d", chatId, userid)
	return nil
}

func GetAllChats() map[int64]models.Chat {
	var (
		chatArray []models.Chat
		chatMap   = make(map[int64]models.Chat)
	)
	err := db.DB.Find(&chatArray).Error
	if err != nil {
		log.Errorf("[Database] GetAllChats: %v", err)
		return chatMap
	}

	for _, i := range chatArray {
		chatMap[i.ChatId] = i
	}

	return chatMap
}

func LoadChatStats() (activeChats, inactiveChats int) {
	activeChats = int(db.CountRows(&models.Chat{}, "is_inactive = ?", false))
	inactiveChats = int(db.CountRows(&models.Chat{}, "is_inactive = ?", true))
	return
}

func LoadActivityStats() (dag, wag, mag int64) {
	now := time.Now()
	dayAgo := now.Add(-24 * time.Hour)
	weekAgo := now.Add(-7 * 24 * time.Hour)
	monthAgo := now.Add(-30 * 24 * time.Hour)

	err := db.DB.Model(&models.Chat{}).
		Where("is_inactive = ? AND last_activity >= ?", false, dayAgo).
		Count(&dag).Error
	if err != nil {
		log.Errorf("[Database][LoadActivityStats] counting daily active groups: %v", err)
	}

	err = db.DB.Model(&models.Chat{}).
		Where("is_inactive = ? AND last_activity >= ?", false, weekAgo).
		Count(&wag).Error
	if err != nil {
		log.Errorf("[Database][LoadActivityStats] counting weekly active groups: %v", err)
	}

	err = db.DB.Model(&models.Chat{}).
		Where("is_inactive = ? AND last_activity >= ?", false, monthAgo).
		Count(&mag).Error
	if err != nil {
		log.Errorf("[Database][LoadActivityStats] counting monthly active groups: %v", err)
	}

	return dag, wag, mag
}
