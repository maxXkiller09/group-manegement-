//go:build testtools

package panel

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/divkix/Alita_Robot/alita/db"
	"github.com/divkix/Alita_Robot/alita/db/models"
	"github.com/divkix/Alita_Robot/alita/locktypes"
)

func locksPath(chatID int64) string {
	return "/panel/api/v1/chats/" + strconv.FormatInt(chatID, 10) + "/locks"
}

func TestGetLocksReturnsCanonicalTypesAndCurrentState(t *testing.T) {
	fixture, chatID := newSettingsFixture(t)
	if err := db.DB.Create(&models.LockSettings{ChatId: chatID, LockType: "url", Locked: true}).Error; err != nil {
		t.Fatalf("seed url lock: %v", err)
	}
	if err := db.DB.Create(&models.LockSettings{ChatId: chatID, LockType: "forward", Locked: false}).Error; err != nil {
		t.Fatalf("seed forward lock: %v", err)
	}

	response := panelRequest(t, fixture.handler, http.MethodGet, locksPath(chatID), readFixture(t, "initdata_main.txt"), "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200 (body %s)", response.Code, response.Body.String())
	}
	var body panelLocksResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode locks response: %v", err)
	}
	if len(body.Types) != len(locktypes.All()) {
		t.Fatalf("types = %v, want all %d supported lock types", body.Types, len(locktypes.All()))
	}
	if len(body.Locked) != 1 || body.Locked[0] != "url" {
		t.Fatalf("locked = %v, want [url]", body.Locked)
	}
	if body.ReadOnly || body.ReadOnlyReason != "" {
		t.Fatalf("read-only = %v/%q, want writable admin view", body.ReadOnly, body.ReadOnlyReason)
	}
}

func TestGetLocksIsReadOnlyForMembers(t *testing.T) {
	fixture := newPanelFixture(t)
	chatID := uniquePanelChatID()
	seedPanelChat(t, chatID, "Locks member view", fixtureNow)

	response := panelRequest(t, fixture.handler, http.MethodGet, locksPath(chatID), readFixture(t, "initdata_main.txt"), "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200 (body %s)", response.Code, response.Body.String())
	}
	var body panelLocksResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode locks response: %v", err)
	}
	if !body.ReadOnly || body.ReadOnlyReason != "not_admin" {
		t.Fatalf("read-only = %v/%q, want true/not_admin", body.ReadOnly, body.ReadOnlyReason)
	}
}

func TestUpdateLocksValidatesWholeRequestBeforeWriting(t *testing.T) {
	for name, payload := range map[string]string{
		"unknown type":            `{"changes":{"unknown":true}}`,
		"wrong type":              `{"changes":{"url":"true"}}`,
		"null value":              `{"changes":{"url":null}}`,
		"mixed valid and invalid": `{"changes":{"url":true,"unknown":false}}`,
		"empty changes":           `{"changes":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			fixture, chatID := newSettingsFixture(t)
			response := panelRequest(t, fixture.handler, http.MethodPatch, locksPath(chatID), readFixture(t, "initdata_main.txt"),
				payload, "application/json")
			if response.Code != http.StatusBadRequest {
				t.Fatalf("PATCH status = %d, want 400 (body %s)", response.Code, response.Body.String())
			}
			var body locksPatchResponse
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode error: %v", err)
			}
			if body.Error == nil {
				t.Fatalf("response = %+v, want validation error", body)
			}
			if count := countChatRows(t, &models.LockSettings{}, chatID); count != 0 {
				t.Fatalf("invalid request wrote %d lock rows", count)
			}
		})
	}
}

func TestUpdateLocksWritesRegisteredTypesAndReturnsState(t *testing.T) {
	fixture, chatID := newSettingsFixture(t)
	payload := `{"changes":{"url":true,"forward":true,"sticker":false}}`
	response := panelRequest(t, fixture.handler, http.MethodPatch, locksPath(chatID), readFixture(t, "initdata_main.txt"),
		payload, "application/json")
	if response.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d, want 200 (body %s)", response.Code, response.Body.String())
	}
	var body locksPatchResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Saved) != 3 || len(body.Failed) != 0 {
		t.Fatalf("saved = %v, failed = %v; want all three writes", body.Saved, body.Failed)
	}
	if len(body.Locked) != 2 || body.Locked[0] != "forward" || body.Locked[1] != "url" {
		t.Fatalf("locked = %v, want [forward url]", body.Locked)
	}
	for key, want := range map[string]bool{"url": true, "forward": true, "sticker": false} {
		var row models.LockSettings
		if err := db.DB.Where("chat_id = ? AND lock_type = ?", chatID, key).Take(&row).Error; err != nil {
			t.Fatalf("load %s lock: %v", key, err)
		}
		if row.Locked != want {
			t.Fatalf("%s locked = %v, want %v", key, row.Locked, want)
		}
	}
}

func TestUpdateLocksRechecksCurrentAdminBeforeWriting(t *testing.T) {
	fixture, chatID := newSettingsFixture(t)
	raw := readFixture(t, "initdata_main.txt")
	path := locksPath(chatID)
	if response := panelRequest(t, fixture.handler, http.MethodGet, path, raw, "", ""); response.Code != http.StatusOK {
		t.Fatalf("prime access status = %d, want 200", response.Code)
	}
	fixture.client.statuses[settingsFixtureUserID] = "member"

	response := panelRequest(t, fixture.handler, http.MethodPatch, path, raw,
		`{"changes":{"url":true}}`, "application/json")
	requireAPIError(t, response, http.StatusForbidden, "not_admin")
	if count := countChatRows(t, &models.LockSettings{}, chatID); count != 0 {
		t.Fatalf("demoted admin wrote %d lock rows", count)
	}
}

func TestUpdateLocksRejectsDemotedBotBeforeWriting(t *testing.T) {
	fixture, chatID := newSettingsFixture(t)
	fixture.client.statuses[999] = "member"

	response := panelRequest(t, fixture.handler, http.MethodPatch, locksPath(chatID), readFixture(t, "initdata_main.txt"),
		`{"changes":{"url":true}}`, "application/json")
	requireAPIError(t, response, http.StatusConflict, "bot_not_admin")
	if count := countChatRows(t, &models.LockSettings{}, chatID); count != 0 {
		t.Fatalf("write without current bot admin created %d lock rows", count)
	}
}

func TestUpdateLocksUnknownLockNeverMutatesKnownLock(t *testing.T) {
	fixture, chatID := newSettingsFixture(t)
	response := panelRequest(t, fixture.handler, http.MethodPatch, locksPath(chatID), readFixture(t, "initdata_main.txt"),
		`{"changes":{"url":true,"not-a-lock":true}}`, "application/json")
	requireAPIError(t, response, http.StatusBadRequest, "invalid_locks")
	var rowCount int64
	if err := db.DB.Model(&models.LockSettings{}).Where("chat_id = ?", chatID).Count(&rowCount).Error; err != nil {
		t.Fatalf("count lock rows: %v", err)
	}
	if rowCount != 0 {
		t.Fatalf("mixed request wrote %d rows", rowCount)
	}
}

func TestLockTypesAllowlistIsSortedAndUnique(t *testing.T) {
	types := locktypes.All()
	if !slices.IsSorted(types) {
		t.Fatalf("lock types are not sorted: %v", types)
	}
	for i := 1; i < len(types); i++ {
		if types[i] == types[i-1] {
			t.Fatalf("duplicate lock type %q", types[i])
		}
	}
	if len(types) == 0 {
		t.Fatal("lock type allowlist is empty")
	}
}


func TestLocksRequireAuthenticatedSession(t *testing.T) {
	fixture := newPanelFixture(t)
	chatID := uniquePanelChatID()
	seedPanelChat(t, chatID, "Locks authentication", fixtureNow)
	path := locksPath(chatID)

	requireAPIError(t, panelRequest(t, fixture.handler, http.MethodGet, path, "", "", ""), http.StatusUnauthorized, CodeMissingInitData)
	requireAPIError(t, panelRequest(t, fixture.handler, http.MethodPatch, path, "", `{"changes":{"url":true}}`, "application/json"), http.StatusUnauthorized, CodeMissingInitData)
}

func TestUpdateLocksRejectsOrdinaryMember(t *testing.T) {
	fixture := newPanelFixture(t)
	chatID := uniquePanelChatID()
	seedPanelChat(t, chatID, "Locks member write", fixtureNow)

	response := panelRequest(t, fixture.handler, http.MethodPatch, locksPath(chatID), readFixture(t, "initdata_main.txt"),
		`{"changes":{"url":true}}`, "application/json")
	requireAPIError(t, response, http.StatusForbidden, "not_admin")
	if count := countChatRows(t, &models.LockSettings{}, chatID); count != 0 {
		t.Fatalf("ordinary member wrote %d lock rows", count)
	}
}
