package settings

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/divkix/Alita_Robot/alita/db"
	"github.com/divkix/Alita_Robot/alita/db/greetings"
	"github.com/divkix/Alita_Robot/alita/db/models"
)

var Welcome = greetingSwitch("greetings.welcome_enabled", true, Admin,
	func(row *models.GreetingSettings) bool { return row.WelcomeSettings.ShouldWelcome }, greetings.SetWelcomeToggle)

var WelcomeText = &Declaration{
	Key: "greetings.welcome_text", Type: Text, Default: db.DefaultWelcome, Right: ChangeInfo,
	read: func(_ context.Context, chatID int64) any {
		row := greetings.GetGreetingSettings(chatID)
		if row.WelcomeSettings == nil {
			return db.DefaultWelcome
		}
		return row.WelcomeSettings.WelcomeText
	},
	allowed: func(value any) error {
		text, ok := value.(string)
		if !ok || utf8.RuneCountInString(text) == 0 || utf8.RuneCountInString(text) > 1024 {
			return fmt.Errorf("welcome text must contain 1 to 1024 characters")
		}
		return validateWelcomeHTML(text)
	},
	write: func(input WriteContext, value any) error {
		row := greetings.GetGreetingSettings(input.ChatID)
		if row.WelcomeSettings == nil {
			return fmt.Errorf("welcome settings are unavailable")
		}
		current := row.WelcomeSettings
		return greetings.SetWelcomeText(input.ChatID, value.(string), current.FileID,
			[]models.Button(current.Button), current.WelcomeType)
	},
}

var Goodbye = greetingSwitch("greetings.goodbye_enabled", false, Admin,
	func(row *models.GreetingSettings) bool { return row.GoodbyeSettings.ShouldGoodbye }, greetings.SetGoodbyeToggle)

var CleanWelcome = greetingSwitch("greetings.clean_welcome", false, ChangeInfo,
	func(row *models.GreetingSettings) bool { return row.WelcomeSettings.CleanWelcome }, greetings.SetCleanWelcomeSetting)

var CleanGoodbye = greetingSwitch("greetings.clean_goodbye", false, ChangeInfo,
	func(row *models.GreetingSettings) bool { return row.GoodbyeSettings.CleanGoodbye }, greetings.SetCleanGoodbyeSetting)

var CleanService = greetingSwitch("greetings.clean_service", false, ChangeInfoBot,
	func(row *models.GreetingSettings) bool { return row.ShouldCleanService }, greetings.SetShouldCleanService)

var AutoApprove = greetingSwitch("greetings.auto_approve", false, ChangeInfoBot,
	func(row *models.GreetingSettings) bool { return row.ShouldAutoApprove }, greetings.SetShouldAutoApprove)

func greetingSwitch(key string, def bool, right Right, read func(*models.GreetingSettings) bool, write func(int64, bool) error) *Declaration {
	return &Declaration{
		Key: key, Type: Switch, Default: def, Right: right,
		read: func(ctx context.Context, chatID int64) any {
			row := greetings.GetGreetingSettings(chatID)
			if row.ID == 0 {
				return nil
			}
			return read(row)
		},
		write: func(input WriteContext, value any) error { return write(input.ChatID, value.(bool)) },
	}
}

// ReadGreetings returns a copied, effective snapshot for status and action paths.
// Missing embedded settings do not discard unrelated stored preferences.
func ReadGreetings(chatID int64) models.GreetingSettings {
	row := *greetings.GetGreetingSettings(chatID)
	welcome, goodbye := *row.WelcomeSettings, *row.GoodbyeSettings
	if row.ID == 0 {
		welcome.ShouldWelcome = Welcome.Default.(bool)
		welcome.CleanWelcome = CleanWelcome.Default.(bool)
		goodbye.ShouldGoodbye = Goodbye.Default.(bool)
		goodbye.CleanGoodbye = CleanGoodbye.Default.(bool)
		row.ShouldCleanService = CleanService.Default.(bool)
		row.ShouldAutoApprove = AutoApprove.Default.(bool)
	}
	row.WelcomeSettings, row.GoodbyeSettings = &welcome, &goodbye
	return row
}
