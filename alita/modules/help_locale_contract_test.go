//go:build testtools

package modules

import (
	"regexp"
	"strings"
	"testing"

	"github.com/divkix/Alita_Robot/alita/i18n"
	"github.com/divkix/Alita_Robot/alita/utils/formatting"
)

var nexGuardHelpLocaleKeys = []string{
	"help_bot_intro", "help_pm_questions", "help_about", "help_donatetext",
	"help_help_msg", "help_pm_intro", "help_configuration_step-3", "help_extend_hint",
	"help_contact_pm", "help_contact_pm_module", "help_button_share", "help_share_text",
	"help_button_add_to_chat", "help_button_about", "help_button_commands_help",
	"help_button_language", "panel_open_button", "help_click_here",
}

func getHelpLocaleText(t *testing.T, code, key string) string {
	t.Helper()
	value, err := i18n.MustNewTranslator(code).GetString(key)
	if err != nil {
		t.Fatalf("%s.yml: %s: %v", code, key, err)
	}
	return value
}

func TestNexGuardHelpLocaleKeyParityAndPlaceholders(t *testing.T) {
	useRealLocales(t)
	for _, code := range localeCodes {
		for _, key := range nexGuardHelpLocaleKeys {
			if _, err := i18n.MustNewTranslator(code).GetString(key); err != nil {
				t.Errorf("%s.yml is missing %s: %v", code, key, err)
			}
		}
		if got := strings.Count(getHelpLocaleText(t, code, "help_about"), "%s"); got != 2 {
			t.Errorf("%s.yml help_about has %d %%s placeholders, want 2", code, got)
		}
		if got := strings.Count(getHelpLocaleText(t, code, "help_pm_intro"), "%s"); got != 1 {
			t.Errorf("%s.yml help_pm_intro has %d %%s placeholders, want 1", code, got)
		}
		if got := strings.Count(getHelpLocaleText(t, code, "help_contact_pm_module"), "{module}"); got != 1 {
			t.Errorf("%s.yml help_contact_pm_module has %d {module} placeholders, want 1", code, got)
		}
	}
}

func TestNexGuardHelpHTMLUsesOnlyApprovedTelegramTags(t *testing.T) {
	useRealLocales(t)
	allowed := regexp.MustCompile(`^(?i:b|i|u|s|code|pre|a)$`)
	htmlKeys := []string{
		"help_bot_intro", "help_pm_questions", "help_about", "help_donatetext",
		"help_pm_intro", "help_configuration_step-3", "help_extend_hint",
		"help_contact_pm", "help_contact_pm_module",
	}
	for _, code := range localeCodes {
		for _, key := range htmlKeys {
			value := getHelpLocaleText(t, code, key)
			for _, match := range angleTagRe.FindAllStringSubmatch(value, -1) {
				if !allowed.MatchString(match[2]) {
					t.Errorf("%s.yml %s contains disallowed Telegram HTML tag %q", code, key, match[0])
				}
			}
		}
		moduleHelp := formatting.ToTelegramHTML(getHelpLocaleText(t, code, "help_help_msg"))
		for _, match := range angleTagRe.FindAllStringSubmatch(moduleHelp, -1) {
			if !allowed.MatchString(match[2]) {
				t.Errorf("%s.yml help_help_msg renders disallowed Telegram HTML tag %q", code, match[0])
			}
		}
	}
}

func TestNexGuardHelpCopyHasNoRemovedLinksOrClaims(t *testing.T) {
	useRealLocales(t)
	noLinkKeys := []string{
		"help_bot_intro", "help_pm_questions", "help_about", "help_help_msg",
		"help_pm_intro", "help_configuration_step-3", "help_donatetext",
		"help_extend_hint", "help_contact_pm", "help_contact_pm_module",
	}
	for _, code := range localeCodes {
		for _, key := range noLinkKeys {
			value := strings.ToLower(getHelpLocaleText(t, code, key))
			for _, forbidden := range []string{"https://", "http://", "github.com", "t.me", "nexguard support"} {
				if strings.Contains(value, forbidden) {
					t.Errorf("%s.yml %s still contains %q", code, key, forbidden)
				}
			}
		}
		for _, key := range []string{"help_help_msg", "help_pm_intro"} {
			value := strings.ToLower(getHelpLocaleText(t, code, key))
			if strings.Contains(value, "/donate") || strings.Contains(value, "donate") {
				t.Errorf("%s.yml %s still mentions donations", code, key)
			}
		}
		about := strings.ToLower(getHelpLocaleText(t, code, "help_about"))
		oldClaims := map[string]string{
			"en": "thousands", "es": "miles", "fr": "milliers",
			"hi": "हजारों", "id": "ribuan", "pt": "milhares", "ru": "тысячи",
		}
		if strings.Contains(about, "2020") || strings.Contains(about, oldClaims[code]) {
			t.Errorf("%s.yml help_about still contains an old activity claim", code)
		}
	}
}

func TestNexGuardDefaultHinglishCopy(t *testing.T) {
	useRealLocales(t)
	wantStart := "<b>🛡️ NexGuard</b>\n<i>Aapke group ki suraksha, bina jhanjhat.</i>\n\n▬▬▬▬▬▬▬▬▬▬▬▬\n🚫 Spam, raid aur fake bots se bachao\n⚡ Warn, mute, ban: ek tap me\n🎛️ Mini App se poora control\n▬▬▬▬▬▬▬▬▬▬▬▬\n\n<b>3 step me shuru karo</b>\n<b>1.</b> Mujhe apne group me add karo\n<b>2.</b> Mujhe admin banao\n<b>3.</b> Neeche <b>Open admin panel</b> dabao"
	if got := getHelpLocaleText(t, "en", "help_bot_intro"); got != wantStart {
		t.Errorf("PM /start copy = %q, want %q", got, wantStart)
	}
	wantGroup := "<b>🛡️ NexGuard active hai</b>\nSettings ke liye <b>Open admin panel</b> dabao.\nCommands ke liye /help likho."
	if got := getHelpLocaleText(t, "en", "help_pm_questions"); got != wantGroup {
		t.Errorf("group /start copy = %q, want %q", got, wantGroup)
	}
	wantButtons := map[string]string{
		"help_button_add_to_chat":   "🚀 Group me add karo",
		"panel_open_button":         "🛡️ Open admin panel",
		"help_button_commands_help": "📚 Help",
		"help_button_language":      "🌐 Language",
		"help_click_here":           "📚 Help in PM",
	}
	for key, want := range wantButtons {
		if got := getHelpLocaleText(t, "en", key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	for key, wantCount := range map[string]int{
		"help_bot_intro": 0, "help_pm_questions": 0,
		"help_button_add_to_chat": 0, "panel_open_button": 0,
		"help_button_commands_help": 0, "help_button_language": 0,
		"help_click_here": 0,
	} {
		if got := strings.Count(getHelpLocaleText(t, "en", key), "%s"); got != wantCount {
			t.Errorf("%s has %d %%s placeholders, want %d", key, got, wantCount)
		}
	}
	if got, want := getHelpLocaleText(t, "en", "help_donatetext"), "Abhi koi donation option nahi hai. NexGuard free hai."; got != want {
		t.Errorf("/donate copy = %q, want %q", got, want)
	}
	for _, code := range localeCodes {
		value := strings.ToLower(getHelpLocaleText(t, code, "help_donatetext"))
		if strings.Contains(value, "nexguard team") || strings.Contains(value, "http://") || strings.Contains(value, "https://") {
			t.Errorf("%s.yml /donate copy still contains owner contact or an external link: %q", code, value)
		}
	}
	about := getHelpLocaleText(t, "en", "help_about")
	if !strings.Contains(about, "🛡️ <b>NexGuard</b> (@%s)") ||
		!strings.Contains(about, "<i>Aapke group ki suraksha, bina jhanjhat.</i>") ||
		!strings.Contains(about, "• <b>Simple:</b>") || !strings.Contains(about, "• <b>Fast:</b>") ||
		!strings.Contains(about, "• <b>Safe:</b>") || !strings.HasSuffix(about, "Version: %s") {
		t.Errorf("About copy does not match the approved brand and placeholders: %q", about)
	}
	if got, want := getHelpLocaleText(t, "en", "help_extend_hint"), "\n\nSab commands ek list mein dekhne ke liye /extend bhejo."; got != want {
		t.Errorf("extend hint = %q, want %q", got, want)
	}
}
