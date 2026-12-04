//go:build testtools

package panel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/divkix/Alita_Robot/alita/db"
	"github.com/divkix/Alita_Robot/alita/db/antiflood"
	"github.com/divkix/Alita_Robot/alita/db/models"
)

func securityPresetsPath(chatID int64) string {
	return fmt.Sprintf("/panel/api/v1/chats/%d/custom-presets", chatID)
}

func TestSecurityPresetKeyWhitelist(t *testing.T) {
	for _, test := range []struct {
		key  string
		want bool
	}{
		{key: "captcha.mode", want: true},
		{key: "antiflood.limit", want: true},
		{key: "antispam.aispam_enabled", want: true},
		{key: "antiraid.raid_time", want: true},
		{key: "warns.limit", want: true},
		{key: "nightmode.enabled", want: true},
		{key: "greetings.welcome_enabled", want: false},
		{key: "rules.rules_text", want: false},
		{key: "locks.active", want: false},
		{key: "digest.enabled", want: false},
		{key: "captcha.unknown", want: false},
		{key: "captcha", want: false},
	} {
		t.Run(test.key, func(t *testing.T) {
			if got := securityPresetKeyAllowed(test.key); got != test.want {
				t.Fatalf("securityPresetKeyAllowed(%q) = %t, want %t", test.key, got, test.want)
			}
		})
	}
}

func ensureSecurityPresetTestTable(t *testing.T) {
	t.Helper()
	if err := db.DB.AutoMigrate(&models.SecurityPreset{}); err != nil {
		t.Fatalf("migrate security preset test table: %v", err)
	}
}

func TestSecurityPresetLimitIsPrivatePerCreatorAndChat(t *testing.T) {
	ensureSecurityPresetTestTable(t)
	chatID := uniquePanelChatID()
	seedPanelChat(t, chatID, "Private preset scope", fixtureNow)
	t.Cleanup(func() { db.DB.Where("chat_id = ?", chatID).Delete(&models.SecurityPreset{}) })
	values_json := []byte(`{"captcha.mode":"text"}`)

	for i := 1; i <= maxSecurityPresetsPerCreator; i++ {
		if err := saveSecurityPreset(context.Background(), chatID, 101, fmt.Sprintf("Preset %d", i), values_json); err != nil {
			t.Fatalf("save creator 101 preset %d: %v", i, err)
		}
	}
	if err := saveSecurityPreset(context.Background(), chatID, 101, "Fourth", values_json); err != errSecurityPresetLimit {
		t.Fatalf("fourth preset error = %v, want limit error", err)
	}
	if err := saveSecurityPreset(context.Background(), chatID, 202, "Private to 202", values_json); err != nil {
		t.Fatalf("second creator should have an independent limit: %v", err)
	}
	if err := saveSecurityPreset(context.Background(), chatID-9_000_000_000_000, 101, "Different chat", values_json); err == nil {
		t.Fatal("saving against a chat without a chats row unexpectedly succeeded")
	}

	var firstCreator, secondCreator int64
	if err := db.DB.Model(&models.SecurityPreset{}).Where("chat_id = ? AND owner_user_id = ?", chatID, 101).Count(&firstCreator).Error; err != nil {
		t.Fatalf("count creator 101 presets: %v", err)
	}
	if err := db.DB.Model(&models.SecurityPreset{}).Where("chat_id = ? AND owner_user_id = ?", chatID, 202).Count(&secondCreator).Error; err != nil {
		t.Fatalf("count creator 202 presets: %v", err)
	}
	if firstCreator != 3 || secondCreator != 1 {
		t.Fatalf("preset counts = %d/%d, want 3/1", firstCreator, secondCreator)
	}
}

func TestSecurityPresetCreateListApplyAndDeleteAPI(t *testing.T) {
	ensureSecurityPresetTestTable(t)
	fixture, chatID := newSettingsFixture(t)
	t.Cleanup(func() { db.DB.Where("chat_id = ?", chatID).Delete(&models.SecurityPreset{}) })
	raw := readFixture(t, "initdata_main.txt")
	path := securityPresetsPath(chatID)

	// A preset belonging to another creator must never appear in this user's list.
	if err := saveSecurityPreset(context.Background(), chatID, settingsFixtureUserID+1, "Other admin", []byte(`{"captcha.mode":"text"}`)); err != nil {
		t.Fatalf("seed private preset: %v", err)
	}

	created := panelRequest(t, fixture.handler, http.MethodPost, path, raw,
		`{"name":"Balanced","changes":{"captcha.mode":"text","antiflood.limit":10}}`, "application/json")
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body %s", created.Code, created.Body.String())
	}

	listed := panelRequest(t, fixture.handler, http.MethodGet, path, raw, "", "")
	if listed.Code != http.StatusOK {
		t.Fatalf("list status = %d, body %s", listed.Code, listed.Body.String())
	}
	var response securityPresetListResponse
	if err := json.Unmarshal(listed.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if response.Limit != 3 || len(response.Presets) != 1 || response.Presets[0].Name != "Balanced" {
		t.Fatalf("list response = %+v, want only this creator's Balanced preset and limit 3", response)
	}

	presetID := response.Presets[0].ID
	updatePath := fmt.Sprintf("%s/%d", path, presetID)
	updated := panelRequest(t, fixture.handler, http.MethodPut, updatePath, raw,
		`{"name":"Balanced v2","changes":{"captcha.mode":"text","antiflood.limit":10}}`, "application/json")
	if updated.Code != http.StatusOK {
		t.Fatalf("update status = %d, body %s", updated.Code, updated.Body.String())
	}
	duplicated := panelRequest(t, fixture.handler, http.MethodPost, updatePath+"/duplicate", raw,
		`{"name":"Balanced copy"}`, "application/json")
	if duplicated.Code != http.StatusCreated {
		t.Fatalf("duplicate status = %d, body %s", duplicated.Code, duplicated.Body.String())
	}
	previewPath := fmt.Sprintf("%s/%d/preview", path, presetID)
	previewed := panelRequest(t, fixture.handler, http.MethodPost, previewPath, raw, `{}`, "application/json")
	if previewed.Code != http.StatusOK {
		t.Fatalf("preview status = %d, body %s", previewed.Code, previewed.Body.String())
	}
	var preview securityPresetPreviewResponse
	if err := json.Unmarshal(previewed.Body.Bytes(), &preview); err != nil {
		t.Fatalf("decode preview: %v", err)
	}
	if len(preview.Changes) != 2 {
		t.Fatalf("preview changes = %+v, want both proposed security changes", preview.Changes)
	}
	var captcha models.CaptchaSettings
	if count := countChatRows(t, &models.CaptchaSettings{}, chatID); count != 0 {
		t.Fatalf("preview created %d captcha rows, want no writes", count)
	}

	applyPath := fmt.Sprintf("%s/%d/apply", path, presetID)
	applied := panelRequest(t, fixture.handler, http.MethodPost, applyPath, raw, `{}`, "application/json")
	if applied.Code != http.StatusOK {
		t.Fatalf("apply status = %d, body %s", applied.Code, applied.Body.String())
	}
	var applyResponse securityPresetApplyResponse
	if err := json.Unmarshal(applied.Body.Bytes(), &applyResponse); err != nil {
		t.Fatalf("decode apply response: %v", err)
	}
	if applyResponse.Undo == nil || len(applyResponse.Undo.Before) != 2 || len(applyResponse.Undo.Expected) != 2 {
		t.Fatalf("apply undo payload = %+v, want verified before/expected values", applyResponse.Undo)
	}
	if err := db.DB.Where("chat_id = ?", chatID).First(&captcha).Error; err != nil {
		t.Fatalf("read applied captcha settings: %v", err)
	}
	if captcha.CaptchaMode != "text" {
		t.Fatalf("applied captcha mode = %q, want text", captcha.CaptchaMode)
	}

	// Simulate another admin changing the flood limit after the preset apply.
	// Undo must restore only the unchanged captcha field and skip this field.
	if err := antiflood.SetFloodContext(context.Background(), chatID, 20); err != nil {
		t.Fatalf("simulate external flood setting change: %v", err)
	}
	undoPath := fmt.Sprintf("%s/%d/undo", path, presetID)
	undoBody, err := json.Marshal(applyResponse.Undo)
	if err != nil {
		t.Fatalf("encode undo payload: %v", err)
	}
	undone := panelRequest(t, fixture.handler, http.MethodPost, undoPath, raw, string(undoBody), "application/json")
	if undone.Code != http.StatusOK {
		t.Fatalf("undo status = %d, body %s", undone.Code, undone.Body.String())
	}
	var undoResponse securityPresetUndoResponse
	if err := json.Unmarshal(undone.Body.Bytes(), &undoResponse); err != nil {
		t.Fatalf("decode undo response: %v", err)
	}
	if len(undoResponse.Saved) != 1 || undoResponse.Saved[0] != "captcha.mode" || len(undoResponse.Skipped) != 1 || undoResponse.Skipped[0] != "antiflood.limit" {
		t.Fatalf("undo result = %+v, want captcha restored and externally changed flood limit skipped", undoResponse)
	}
	if err := db.DB.Where("chat_id = ?", chatID).First(&captcha).Error; err != nil {
		t.Fatalf("read restored captcha settings: %v", err)
	}
	if captcha.CaptchaMode != "math" {
		t.Fatalf("restored captcha mode = %q, want math", captcha.CaptchaMode)
	}
	flood := antiflood.GetFloodContext(context.Background(), chatID)
	if flood.Limit != 20 {
		t.Fatalf("flood limit after guarded undo = %d, want external value 20 preserved", flood.Limit)
	}

	listed = panelRequest(t, fixture.handler, http.MethodGet, path, raw, "", "")
	if err := json.Unmarshal(listed.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode list before deleting presets: %v", err)
	}
	for _, savedPreset := range response.Presets {
		deleted := panelRequest(t, fixture.handler, http.MethodDelete, fmt.Sprintf("%s/%d", path, savedPreset.ID), raw, "{}", "application/json")
		if deleted.Code != http.StatusOK {
			t.Fatalf("delete preset %d status = %d, body %s", savedPreset.ID, deleted.Code, deleted.Body.String())
		}
	}
	listed = panelRequest(t, fixture.handler, http.MethodGet, path, raw, "", "")
	if err := json.Unmarshal(listed.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode list after delete: %v", err)
	}
	if len(response.Presets) != 0 {
		t.Fatalf("presets after deleting all owner presets = %+v, want empty", response.Presets)
	}
}

func TestSecurityPresetAuthenticationAndLimitedAdminRights(t *testing.T) {
	fixture, chatID := newSettingsFixture(t)
	path := securityPresetsPath(chatID)
	unauthenticated := panelRequest(t, fixture.handler, http.MethodGet, path, "", "", "")
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list status = %d, want 401", unauthenticated.Code)
	}

	memberFixture := newPanelFixture(t)
	memberChatID := uniquePanelChatID()
	seedPanelChat(t, memberChatID, "Preset member access", fixtureNow)
	memberWrite := panelRequest(t, memberFixture.handler, http.MethodPost, securityPresetsPath(memberChatID),
		readFixture(t, "initdata_main.txt"),
		`{"name":"Member","changes":{"captcha.mode":"text"}}`, "application/json")
	if memberWrite.Code != http.StatusForbidden {
		t.Fatalf("ordinary member create status = %d, want 403 (body %s)", memberWrite.Code, memberWrite.Body.String())
	}

	limitedFixture, limitedChatID := newSettingsFixture(t)
	limitedPath := securityPresetsPath(limitedChatID)
	limitedRaw := readFixture(t, "initdata_main.txt")
	createdForApply := panelRequest(t, limitedFixture.handler, http.MethodPost, limitedPath, limitedRaw,
		`{"name":"Restricted","changes":{"antispam.probation_enabled":true}}`, "application/json")
	if createdForApply.Code != http.StatusCreated {
		t.Fatalf("full admin preset create status = %d, want 201 (body %s)", createdForApply.Code, createdForApply.Body.String())
	}
	limitedFixture.client.rights[settingsFixtureUserID] = panelFakeRights{canChangeInfo: true}
	limitedWrite := panelRequest(t, limitedFixture.handler, http.MethodPost, limitedPath, limitedRaw,
		`{"name":"Restricted copy","changes":{"antispam.probation_enabled":true}}`, "application/json")
	if limitedWrite.Code != http.StatusForbidden {
		t.Fatalf("limited admin restricted-setting create status = %d, want 403 (body %s)", limitedWrite.Code, limitedWrite.Body.String())
	}
	listedForApply := panelRequest(t, limitedFixture.handler, http.MethodGet, limitedPath, limitedRaw, "", "")
	var limitedList securityPresetListResponse
	if err := json.Unmarshal(listedForApply.Body.Bytes(), &limitedList); err != nil || len(limitedList.Presets) != 1 {
		t.Fatalf("list preset for limited apply = %+v, error %v", limitedList, err)
	}
	applyLimited := panelRequest(t, limitedFixture.handler, http.MethodPost,
		fmt.Sprintf("%s/%d/apply", limitedPath, limitedList.Presets[0].ID), limitedRaw, `{}`, "application/json")
	if applyLimited.Code != http.StatusForbidden {
		t.Fatalf("limited admin preset apply status = %d, want 403 (body %s)", applyLimited.Code, applyLimited.Body.String())
	}
}

func TestSecurityPresetRejectsNonSecurityAndInvalidValues(t *testing.T) {
	ensureSecurityPresetTestTable(t)
	fixture, chatID := newSettingsFixture(t)
	t.Cleanup(func() { db.DB.Where("chat_id = ?", chatID).Delete(&models.SecurityPreset{}) })
	raw := readFixture(t, "initdata_main.txt")
	path := securityPresetsPath(chatID)
	for _, body := range []string{
		`{"name":"Bad","changes":{"greetings.welcome_enabled":true}}`,
		`{"name":"Bad","changes":{"captcha.mode":"not-a-mode"}}`,
		`{"name":"Bad","changes":{"captcha.timeout":1000}}`,
	} {
		recorder := panelRequest(t, fixture.handler, http.MethodPost, path, raw, body, "application/json")
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("body %s status = %d, want 400 (response %s)", body, recorder.Code, recorder.Body.String())
		}
	}
	var count int64
	if err := db.DB.Model(&models.SecurityPreset{}).Where("chat_id = ?", chatID).Count(&count).Error; err != nil {
		t.Fatalf("count rejected presets: %v", err)
	}
	if count != 0 {
		t.Fatalf("invalid requests created %d presets, want 0", count)
	}
}
