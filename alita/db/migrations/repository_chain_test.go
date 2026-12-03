package migrations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRepositoryMigrationChain(t *testing.T) {
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("ALITA_TEST_MIGRATION_CHAIN")), "true") {
		t.Skip("set ALITA_TEST_MIGRATION_CHAIN=true to test the repository migrations against an empty PostgreSQL database")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Fatal("DATABASE_URL is required when ALITA_TEST_MIGRATION_CHAIN=true")
	}

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open PostgreSQL: %v", err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		t.Fatalf("get PostgreSQL handle: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close PostgreSQL: %v", err)
		}
	})

	var relations int64
	if err := database.Raw(`
		SELECT COUNT(*)
		FROM pg_catalog.pg_class AS c
		JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema()
		  AND c.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
	`).Scan(&relations).Error; err != nil {
		t.Fatalf("inspect PostgreSQL schema: %v", err)
	}
	if relations != 0 {
		t.Fatalf("refusing to run repository migrations against a nonempty current schema (%d relations)", relations)
	}

	migrationsPath, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve repository migrations path: %v", err)
	}
	runner := &MigrationRunner{db: database, migrationsPath: migrationsPath}
	files, err := runner.getMigrationFiles()
	if err != nil {
		t.Fatalf("list repository migrations: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("repository migrations directory contains no SQL files")
	}

	if err := runner.RunMigrations(); err != nil {
		t.Fatalf("apply repository migration chain: %v", err)
	}

	assertGoodbyeDefaultOffPreservesExistingGroups(t, database, migrationsPath)

	var timezoneAwareCaptchaColumns int64
	if err := database.Raw(`
		SELECT COUNT(*)
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = 'captcha_attempts'
		  AND column_name IN ('created_at', 'updated_at', 'expires_at')
		  AND data_type = 'timestamp with time zone'
	`).Scan(&timezoneAwareCaptchaColumns).Error; err != nil {
		t.Fatalf("inspect captcha attempt timestamp types: %v", err)
	}
	if timezoneAwareCaptchaColumns != 3 {
		t.Fatalf("timezone-aware captcha attempt timestamp columns = %d, want 3", timezoneAwareCaptchaColumns)
	}

	assertBlacklistActionsAccepted(t, database)
	assertJoinRequestCaptchaMigrationIdempotent(t, database, migrationsPath)
	assertSecurityPresetsConstraints(t, database)

	var records []SchemaMigration
	if err := database.Order("version").Find(&records).Error; err != nil {
		t.Fatalf("load applied migration records: %v", err)
	}
	if len(records) != len(files) {
		t.Fatalf("recorded migrations = %d, repository files = %d", len(records), len(files))
	}

	recorded := make(map[string]bool, len(records))
	for _, record := range records {
		recorded[record.Version] = true
		if record.Checksum == "" {
			t.Errorf("migration %s has an empty checksum", record.Version)
		}
	}
	for _, file := range files {
		version := filepath.Base(file)
		if !recorded[version] {
			t.Errorf("migration %s was not recorded", version)
		}
	}
}

// assertBlacklistActionsAccepted writes every blacklist action the bot stores
// (the column default, the "warn" set by AddBlacklist and each /blaction
// option) into the migrated schema. All writes are rolled back.
func assertBlacklistActionsAccepted(t *testing.T, database *gorm.DB) {
	t.Helper()

	const chatID = int64(-1001234567890)
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatalf("begin blacklist action check: %v", tx.Error)
	}
	defer tx.Rollback()

	if err := tx.Exec(`INSERT INTO chats (chat_id, chat_name) VALUES (?, 'blacklist action check')`, chatID).Error; err != nil {
		t.Fatalf("insert chat for blacklist action check: %v", err)
	}
	if err := tx.Exec(`INSERT INTO blacklists (chat_id, word) VALUES (?, 'default-action')`, chatID).Error; err != nil {
		t.Errorf("blacklist row with the column default action rejected: %v", err)
		return
	}

	for _, action := range []string{"warn", "mute", "kick", "ban", "none"} {
		savepoint := "blacklist_action_" + action
		if err := tx.SavePoint(savepoint).Error; err != nil {
			t.Fatalf("savepoint %s: %v", savepoint, err)
		}
		if err := tx.Exec(`INSERT INTO blacklists (chat_id, word, action) VALUES (?, ?, ?)`, chatID, "insert-"+action, action).Error; err != nil {
			t.Errorf("insert blacklist row with action %q rejected: %v", action, err)
		}
		if err := tx.RollbackTo(savepoint).Error; err != nil {
			t.Fatalf("rollback to %s: %v", savepoint, err)
		}

		if err := tx.SavePoint(savepoint).Error; err != nil {
			t.Fatalf("savepoint %s: %v", savepoint, err)
		}
		if err := tx.Exec(`UPDATE blacklists SET action = ? WHERE chat_id = ?`, action, chatID).Error; err != nil {
			t.Errorf("set blacklist action %q rejected: %v", action, err)
		}
		if err := tx.RollbackTo(savepoint).Error; err != nil {
			t.Fatalf("rollback to %s: %v", savepoint, err)
		}
	}
}

// Reapply both the SQL consumed by psql and the runner's cleaned statements.
// All DDL and applicant writes are rolled back after checking the trigger.
func assertJoinRequestCaptchaMigrationIdempotent(t *testing.T, database *gorm.DB, migrationsPath string) {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(migrationsPath, "20261103120000_add_join_request_captcha.sql"))
	if err != nil {
		t.Fatalf("read join-request captcha migration: %v", err)
	}
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatalf("begin join-request captcha migration check: %v", tx.Error)
	}
	defer tx.Rollback()

	runner := &MigrationRunner{}
	for _, sql := range []string{string(content), cleanSupabaseSQL(string(content))} {
		for _, statement := range runner.splitSQLStatements(sql) {
			if err := tx.Exec(statement).Error; err != nil {
				t.Fatalf("reapply join-request captcha migration: %v", err)
			}
		}
	}

	const chatID = int64(-1001234567891)
	const firstName = "Applicant <b>名</b>"
	if err := tx.Exec(`INSERT INTO chats (chat_id, chat_name) VALUES (?, 'join-request captcha migration check')`, chatID).Error; err != nil {
		t.Fatalf("insert chat for join-request captcha migration check: %v", err)
	}
	if err := tx.Exec(`
		INSERT INTO join_request_captchas
			(chat_id, user_id, user_chat_id, first_name, answer, created_at, updated_at, expires_at)
		VALUES (?, 1, 2, ?, '42', CURRENT_TIMESTAMP - INTERVAL '1 minute',
			CURRENT_TIMESTAMP - INTERVAL '1 minute', CURRENT_TIMESTAMP + INTERVAL '4 minutes')
	`, chatID, firstName).Error; err != nil {
		t.Fatalf("insert applicant challenge: %v", err)
	}
	var stored struct {
		FirstName      string
		TriggerUpdated bool
	}
	if err := tx.Raw(`
		UPDATE join_request_captchas SET message_id = 123 WHERE chat_id = ?
		RETURNING first_name, updated_at > created_at AS trigger_updated
	`, chatID).Scan(&stored).Error; err != nil {
		t.Fatalf("update applicant challenge after migration reapplication: %v", err)
	}
	if stored.FirstName != firstName || !stored.TriggerUpdated {
		t.Fatalf("reapplied migration persisted %+v, want first name %q and updated timestamp", stored, firstName)
	}
}

// assertSecurityPresetsConstraints verifies creator-scoped uniqueness, JSON
// object validation and chat deletion cleanup for private security presets.
func assertSecurityPresetsConstraints(t *testing.T, database *gorm.DB) {
	t.Helper()

	const chatID = int64(-1001234567892)
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatalf("begin security preset constraint check: %v", tx.Error)
	}
	defer tx.Rollback()

	if err := tx.Exec(`INSERT INTO chats (chat_id, chat_name) VALUES (?, 'security preset constraint check')`, chatID).Error; err != nil {
		t.Fatalf("insert chat for security preset constraint check: %v", err)
	}
	insert := `INSERT INTO custom_presets (chat_id, owner_user_id, name, values_json) VALUES (?, ?, ?, ?::jsonb)`
	if err := tx.Exec(insert, chatID, 101, "Balanced", `{"captcha.mode":"text"}`).Error; err != nil {
		t.Fatalf("insert first security preset: %v", err)
	}
	if err := tx.Exec(insert, chatID, 202, "Balanced", `{"captcha.mode":"math"}`).Error; err != nil {
		t.Fatalf("same preset name should be private to another creator: %v", err)
	}
	if err := tx.SavePoint("security_preset_duplicate").Error; err != nil {
		t.Fatalf("savepoint before duplicate preset check: %v", err)
	}
	if err := tx.Exec(insert, chatID, 101, "Balanced", `{"captcha.mode":"math"}`).Error; err == nil {
		t.Fatal("duplicate preset name for the same creator unexpectedly succeeded")
	}
	if err := tx.RollbackTo("security_preset_duplicate").Error; err != nil {
		t.Fatalf("rollback duplicate preset check: %v", err)
	}
	if err := tx.SavePoint("security_preset_json").Error; err != nil {
		t.Fatalf("savepoint before JSON constraint check: %v", err)
	}
	if err := tx.Exec(insert, chatID, 303, "Invalid", `[]`).Error; err == nil {
		t.Fatal("non-object preset values_json unexpectedly passed the JSONB constraint")
	}
	if err := tx.RollbackTo("security_preset_json").Error; err != nil {
		t.Fatalf("rollback JSON constraint check: %v", err)
	}
	if err := tx.Exec(`DELETE FROM chats WHERE chat_id = ?`, chatID).Error; err != nil {
		t.Fatalf("delete preset owner chat: %v", err)
	}
	var remaining int64
	if err := tx.Raw(`SELECT COUNT(*) FROM custom_presets WHERE chat_id = ?`, chatID).Scan(&remaining).Error; err != nil {
		t.Fatalf("count presets after chat deletion: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("presets remaining after chat deletion = %d, want 0", remaining)
	}
}

// assertGoodbyeDefaultOffPreservesExistingGroups verifies the rollout boundary:
// legacy groups without a greeting row keep their effective ON default, explicit
// existing values remain unchanged, and newly-created greeting rows default OFF.
func assertGoodbyeDefaultOffPreservesExistingGroups(t *testing.T, database *gorm.DB, migrationsPath string) {
	t.Helper()

	const (
		existingOnID  = int64(-1001234567801)
		existingOffID = int64(-1001234567802)
		legacyNoRowID = int64(-1001234567803)
		newGroupID    = int64(-1001234567804)
	)

	tx := database.Begin()
	if tx.Error != nil {
		t.Fatalf("begin goodbye default check: %v", tx.Error)
	}
	defer tx.Rollback()

	for _, chatID := range []int64{existingOnID, existingOffID, legacyNoRowID} {
		if err := tx.Exec(`INSERT INTO chats (chat_id, chat_name) VALUES (?, 'goodbye default check')`, chatID).Error; err != nil {
			t.Fatalf("insert chat %d for goodbye default check: %v", chatID, err)
		}
	}
	for _, row := range []struct {
		chatID  int64
		enabled bool
	}{{existingOnID, true}, {existingOffID, false}} {
		if err := tx.Exec(`INSERT INTO greetings (chat_id, goodbye_enabled) VALUES (?, ?)`, row.chatID, row.enabled).Error; err != nil {
			t.Fatalf("insert existing greeting row for chat %d: %v", row.chatID, err)
		}
	}

	content, err := os.ReadFile(filepath.Join(migrationsPath, "20261202120000_goodbye_default_off.sql"))
	if err != nil {
		t.Fatalf("read goodbye default migration: %v", err)
	}
	runner := &MigrationRunner{}
	for _, statement := range runner.splitSQLStatements(string(content)) {
		if err := tx.Exec(statement).Error; err != nil {
			t.Fatalf("apply goodbye default migration statement: %v", err)
		}
	}

	for _, want := range []struct {
		chatID  int64
		enabled bool
	}{{existingOnID, true}, {existingOffID, false}, {legacyNoRowID, true}} {
		var got bool
		if err := tx.Raw(`SELECT goodbye_enabled FROM greetings WHERE chat_id = ?`, want.chatID).Scan(&got).Error; err != nil {
			t.Fatalf("read goodbye setting for chat %d: %v", want.chatID, err)
		}
		if got != want.enabled {
			t.Errorf("chat %d goodbye_enabled = %t, want %t", want.chatID, got, want.enabled)
		}
	}

	if err := tx.Exec(`INSERT INTO chats (chat_id, chat_name) VALUES (?, 'new group after migration')`, newGroupID).Error; err != nil {
		t.Fatalf("insert new chat after migration: %v", err)
	}
	if err := tx.Exec(`INSERT INTO greetings (chat_id) VALUES (?)`, newGroupID).Error; err != nil {
		t.Fatalf("insert new greeting row: %v", err)
	}
	var newDefault bool
	if err := tx.Raw(`SELECT goodbye_enabled FROM greetings WHERE chat_id = ?`, newGroupID).Scan(&newDefault).Error; err != nil {
		t.Fatalf("read new group goodbye default: %v", err)
	}
	if newDefault {
		t.Fatalf("new group goodbye_enabled = true, want false")
	}
}
