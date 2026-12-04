package panel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	log "github.com/sirupsen/logrus"

	"github.com/divkix/Alita_Robot/alita/db"
	"github.com/divkix/Alita_Robot/alita/db/models"
	chatsettings "github.com/divkix/Alita_Robot/alita/settings"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxSecurityPresetsPerCreator = 3
const maxSecurityPresetNameRunes = 32
const maxSecurityPresetChanges = 40

var securityPresetModules = map[string]bool{
	"captcha":   true,
	"antiflood": true,
	"antispam":  true,
	"antiraid":  true,
	"warns":     true,
	"nightmode": true,
}

type securityPresetRecord struct {
	ID        int64           `json:"id" gorm:"column:id"`
	Name      string          `json:"name" gorm:"column:name"`
	Changes   json.RawMessage `json:"changes" gorm:"column:values_json"`
	CreatedAt time.Time       `json:"created_at" gorm:"column:created_at"`
}

type securityPresetCreateRequest struct {
	Name    string                     `json:"name"`
	Changes map[string]json.RawMessage `json:"changes"`
}

type securityPresetListResponse struct {
	Presets []securityPresetRecord `json:"presets"`
	Limit   int                    `json:"limit"`
}

// Security presets are private to the creator within one group. Only security
// settings are accepted; values are validated against the same declarations as
// PATCH /settings and are validated again when a preset is applied.
func securityPresetKeyAllowed(key string) bool {
	module, field, ok := strings.Cut(key, ".")
	if !ok || field == "" || !securityPresetModules[module] {
		return false
	}
	declaration, exists := chatsettings.Lookup(key)
	return exists && declaration != nil
}

func (p *Panel) handleSecurityPresetsGet(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}
	var records []models.SecurityPreset
	if err := db.DB.WithContext(r.Context()).
		Where("chat_id = ? AND owner_user_id = ?", access.ChatID, session.User.ID).
		Order("created_at ASC, id ASC").
		Limit(maxSecurityPresetsPerCreator).
		Find(&records).Error; err != nil {
		log.WithError(err).WithFields(log.Fields{"chat_id": access.ChatID, "owner_user_id": session.User.ID}).Error("[SecurityPresets] failed to list presets")
		writeJSONError(w, http.StatusInternalServerError, "preset_read_failed", "could not load saved presets")
		return
	}
	presets := make([]securityPresetRecord, 0, len(records))
	for _, record := range records {
		presets = append(presets, securityPresetRecord{
			ID: record.ID, Name: record.Name, Changes: record.Changes, CreatedAt: record.CreatedAt,
		})
	}
	writeJSON(w, http.StatusOK, securityPresetListResponse{Presets: presets, Limit: maxSecurityPresetsPerCreator})
}

func (p *Panel) handleSecurityPresetCreate(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok || !requireWritable(w, access) {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}

	var body securityPresetCreateRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset", "send a preset name and a changes object")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || utf8.RuneCountInString(body.Name) > maxSecurityPresetNameRunes {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset_name", "preset name must be 1 to 32 characters")
		return
	}
	if len(body.Changes) == 0 || len(body.Changes) > maxSecurityPresetChanges {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset_changes", "save between 1 and 40 security settings")
		return
	}
	for key := range body.Changes {
		if !securityPresetKeyAllowed(key) {
			writeJSONError(w, http.StatusBadRequest, "invalid_preset_setting", "presets can contain only supported security settings")
			return
		}
	}

	input := chatsettings.WriteContext{Context: r.Context(), ChatID: access.ChatID, Title: access.Title, Bot: p.bot}
	current := settingsIndex(panelSettings(r.Context(), access))
	updates, fieldErrors := validateSettingsChanges(input, body.Changes, current)
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, settingsPatchResponse{
			Error:  &apiError{Code: "invalid_preset_changes", Message: "one or more preset values are invalid"},
			Errors: fieldErrors,
		})
		return
	}
	encoded, err := json.Marshal(updates)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset_changes", "preset values could not be encoded")
		return
	}
	if !p.requirePermission(w, r, access, session.User.ID, settingsPermission(updates)) {
		return
	}
	if err := saveSecurityPreset(r.Context(), access.ChatID, session.User.ID, body.Name, encoded); err != nil {
		if errors.Is(err, errSecurityPresetLimit) {
			writeJSONError(w, http.StatusConflict, "preset_limit_reached", "you can save up to 3 security presets in this group")
			return
		}
		if errors.Is(err, errSecurityPresetNameExists) {
			writeJSONError(w, http.StatusConflict, "preset_name_exists", "you already have a preset with this name in this group")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "preset_save_failed", "could not save this preset")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"saved": true})
}

func (p *Panel) handleSecurityPresetUpdate(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok || !requireWritable(w, access) {
		return
	}
	presetID, ok := parseSecurityPresetID(w, r)
	if !ok {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}
	var body securityPresetCreateRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset", "send a preset name and a changes object")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || utf8.RuneCountInString(body.Name) > maxSecurityPresetNameRunes || len(body.Changes) == 0 || len(body.Changes) > maxSecurityPresetChanges {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset", "preset name must be 1 to 32 characters and include 1 to 40 settings")
		return
	}
	for key := range body.Changes {
		if !securityPresetKeyAllowed(key) {
			writeJSONError(w, http.StatusBadRequest, "invalid_preset_setting", "presets can contain only supported security settings")
			return
		}
	}
	input := chatsettings.WriteContext{Context: r.Context(), ChatID: access.ChatID, Title: access.Title, Bot: p.bot}
	current := settingsIndex(panelSettings(r.Context(), access))
	updates, fieldErrors := validateSettingsChanges(input, body.Changes, current)
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, settingsPatchResponse{Error: &apiError{Code: "invalid_preset_changes", Message: "one or more preset values are invalid"}, Errors: fieldErrors})
		return
	}
	encoded, err := json.Marshal(updates)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset_changes", "preset values could not be encoded")
		return
	}
	if !p.requirePermission(w, r, access, session.User.ID, settingsPermission(updates)) {
		return
	}
	result := db.DB.WithContext(r.Context()).Model(&models.SecurityPreset{}).
		Where("id = ? AND chat_id = ? AND owner_user_id = ?", presetID, access.ChatID, session.User.ID).
		Updates(map[string]any{"name": body.Name, "values_json": encoded, "updated_at": time.Now()})
	if result.Error != nil {
		writeJSONError(w, http.StatusConflict, "preset_update_conflict", "could not update this preset; check whether the name is already used")
		return
	}
	if result.RowsAffected == 0 {
		writeJSONError(w, http.StatusNotFound, "preset_not_found", "this preset was not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"updated": true})
}

func (p *Panel) handleSecurityPresetDuplicate(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok || !requireWritable(w, access) {
		return
	}
	presetID, ok := parseSecurityPresetID(w, r)
	if !ok {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset", "send a new preset name")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || utf8.RuneCountInString(body.Name) > maxSecurityPresetNameRunes {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset_name", "preset name must be 1 to 32 characters")
		return
	}
	var source models.SecurityPreset
	if err := db.DB.WithContext(r.Context()).Where("id = ? AND chat_id = ? AND owner_user_id = ?", presetID, access.ChatID, session.User.ID).First(&source).Error; err != nil {
		writeJSONError(w, http.StatusNotFound, "preset_not_found", "this preset was not found")
		return
	}
	if err := saveSecurityPreset(r.Context(), access.ChatID, session.User.ID, body.Name, source.Changes); err != nil {
		if errors.Is(err, errSecurityPresetLimit) || errors.Is(err, errSecurityPresetNameExists) {
			writeJSONError(w, http.StatusConflict, "preset_duplicate_conflict", "preset limit reached or name already exists")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "preset_duplicate_failed", "could not duplicate this preset")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"duplicated": true})
}

var errSecurityPresetLimit = errors.New("security preset limit reached")
var errSecurityPresetNameExists = errors.New("security preset name already exists")

func saveSecurityPreset(ctx context.Context, chatID, creatorID int64, name string, changes []byte) error {
	if db.DB == nil {
		return errors.New("database not initialized")
	}
	return db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the parent chat row so simultaneous creates cannot exceed the
		// per-creator limit. SQLite test fixtures ignore the locking clause;
		// PostgreSQL serializes concurrent creates for the same chat.
		var chat models.Chat
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("chat_id = ?", chatID).First(&chat).Error; err != nil {
			return fmt.Errorf("lock chat for preset create: %w", err)
		}
		var count int64
		if err := tx.Model(&models.SecurityPreset{}).Where("chat_id = ? AND owner_user_id = ?", chatID, creatorID).Count(&count).Error; err != nil {
			return fmt.Errorf("count security presets: %w", err)
		}
		if count >= maxSecurityPresetsPerCreator {
			return errSecurityPresetLimit
		}
		preset := models.SecurityPreset{
			ChatID: chatID, CreatorUserID: creatorID, Name: name,
			Changes: json.RawMessage(changes),
		}
		result := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "chat_id"}, {Name: "owner_user_id"}, {Name: "name"}},
			DoNothing: true,
		}).Create(&preset)
		if result.Error != nil {
			return fmt.Errorf("insert security preset: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return errSecurityPresetNameExists
		}
		return nil
	})
}

func (p *Panel) handleSecurityPresetDelete(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok || !requireWritable(w, access) {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}
	presetID, ok := parseSecurityPresetID(w, r)
	if !ok {
		return
	}
	result := db.DB.WithContext(r.Context()).Exec(
		"DELETE FROM custom_presets WHERE id = ? AND chat_id = ? AND owner_user_id = ?",
		presetID, access.ChatID, session.User.ID,
	)
	if result.Error != nil {
		writeJSONError(w, http.StatusInternalServerError, "preset_delete_failed", "could not delete this preset")
		return
	}
	if result.RowsAffected == 0 {
		writeJSONError(w, http.StatusNotFound, "preset_not_found", "this preset was not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

type securityPresetDiff struct {
	Key     string `json:"key"`
	Current any    `json:"current"`
	Target  any    `json:"target"`
}

type securityPresetPreviewResponse struct {
	Name    string               `json:"name"`
	Changes []securityPresetDiff `json:"changes"`
}

type securityPresetUndoPayload struct {
	Before   map[string]json.RawMessage `json:"before"`
	Expected map[string]json.RawMessage `json:"expected"`
}

type securityPresetApplyResponse struct {
	settingsPatchResponse
	Undo *securityPresetUndoPayload `json:"undo,omitempty"`
}

type securityPresetUndoResponse struct {
	Saved   []string          `json:"saved"`
	Skipped []string          `json:"skipped"`
	Failed  map[string]string `json:"failed"`
	Modules []settingsModule  `json:"modules"`
	Error   *apiError         `json:"error,omitempty"`
}

func (p *Panel) loadOwnedSecurityPreset(w http.ResponseWriter, r *http.Request, chatID, creatorID, presetID int64) (securityPresetRecord, map[string]json.RawMessage, bool) {
	var record models.SecurityPreset
	if err := db.DB.WithContext(r.Context()).
		Where("id = ? AND chat_id = ? AND owner_user_id = ?", presetID, chatID, creatorID).
		First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONError(w, http.StatusNotFound, "preset_not_found", "this preset was not found")
		} else {
			writeJSONError(w, http.StatusInternalServerError, "preset_read_failed", "could not load this preset")
		}
		return securityPresetRecord{}, nil, false
	}
	preset := securityPresetRecord{ID: record.ID, Name: record.Name, Changes: record.Changes, CreatedAt: record.CreatedAt}
	var changes map[string]json.RawMessage
	if err := json.Unmarshal(preset.Changes, &changes); err != nil || len(changes) == 0 {
		writeJSONError(w, http.StatusConflict, "preset_invalid", "this saved preset is invalid and cannot be applied")
		return securityPresetRecord{}, nil, false
	}
	for key := range changes {
		if !securityPresetKeyAllowed(key) {
			writeJSONError(w, http.StatusConflict, "preset_invalid", "this saved preset contains an unsupported setting")
			return securityPresetRecord{}, nil, false
		}
	}
	return preset, changes, true
}

func (p *Panel) handleSecurityPresetPreview(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok || !requireWritable(w, access) {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}
	presetID, ok := parseSecurityPresetID(w, r)
	if !ok {
		return
	}
	preset, changes, ok := p.loadOwnedSecurityPreset(w, r, access.ChatID, session.User.ID, presetID)
	if !ok {
		return
	}
	input := chatsettings.WriteContext{Context: r.Context(), ChatID: access.ChatID, Title: access.Title, Bot: p.bot}
	current := settingsIndex(panelSettings(r.Context(), access))
	updates, fieldErrors := validateSettingsChanges(input, changes, current)
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusConflict, settingsPatchResponse{
			Error:  &apiError{Code: "preset_no_longer_valid", Message: "this preset no longer passes current settings validation"},
			Errors: fieldErrors,
		})
		return
	}
	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	diff := make([]securityPresetDiff, 0, len(keys))
	for _, key := range keys {
		field := current[key]
		if !reflect.DeepEqual(field.Value, updates[key]) {
			diff = append(diff, securityPresetDiff{Key: key, Current: field.Value, Target: updates[key]})
		}
	}
	writeJSON(w, http.StatusOK, securityPresetPreviewResponse{Name: preset.Name, Changes: diff})
}

func (p *Panel) handleSecurityPresetApply(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok || !requireWritable(w, access) {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}
	presetID, ok := parseSecurityPresetID(w, r)
	if !ok {
		return
	}
	_, changes, ok := p.loadOwnedSecurityPreset(w, r, access.ChatID, session.User.ID, presetID)
	if !ok {
		return
	}
	input := chatsettings.WriteContext{Context: r.Context(), ChatID: access.ChatID, Title: access.Title, Bot: p.bot}
	current := settingsIndex(panelSettings(r.Context(), access))
	updates, fieldErrors := validateSettingsChanges(input, changes, current)
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusConflict, settingsPatchResponse{
			Error:  &apiError{Code: "preset_no_longer_valid", Message: "this preset no longer passes current settings validation"},
			Errors: fieldErrors,
		})
		return
	}
	if !p.requirePermission(w, r, access, session.User.ID, settingsPermission(updates)) {
		return
	}
	saved, failed := applySettingsChanges(input, updates)
	response := securityPresetApplyResponse{settingsPatchResponse: settingsPatchResponse{Saved: saved, Failed: failed}}
	before := make(map[string]json.RawMessage, len(saved))
	expected := make(map[string]json.RawMessage, len(saved))
	for _, key := range saved {
		previous, err := json.Marshal(current[key].Value)
		if err != nil {
			continue
		}
		after, err := json.Marshal(updates[key])
		if err != nil {
			continue
		}
		before[key], expected[key] = previous, after
	}
	if len(before) > 0 && len(before) == len(expected) {
		response.Undo = &securityPresetUndoPayload{Before: before, Expected: expected}
	}
	updated := panelSettings(r.Context(), access)
	response.Modules, response.ReadOnly, response.ReadOnlyReason = updated.Modules, updated.ReadOnly, updated.ReadOnlyReason
	if len(failed) > 0 {
		response.Error = &apiError{Code: "partial_failure", Message: "some preset settings were saved and some were not"}
		writeJSON(w, http.StatusInternalServerError, response)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

// Undo restores only fields whose live value still equals the value applied by
// the preset. Any field changed elsewhere since apply is skipped, never overwritten.
func securityPresetUndoChanges(body securityPresetUndoPayload, presetChanges map[string]json.RawMessage, current map[string]settingsField) (map[string]any, []string, error) {
	if len(body.Before) == 0 || len(body.Before) != len(body.Expected) {
		return nil, nil, errors.New("undo needs matching before and expected settings")
	}
	updates := make(map[string]any, len(body.Before))
	skipped := make([]string, 0)
	for key, previousRaw := range body.Before {
		if _, belongsToPreset := presetChanges[key]; !belongsToPreset {
			return nil, nil, errors.New("undo contains a setting outside this preset")
		}
		field, exists := current[key]
		expectedRaw, hasExpected := body.Expected[key]
		if !exists || !hasExpected || !securityPresetKeyAllowed(key) {
			return nil, nil, errors.New("undo contains an unsupported setting")
		}
		expected, message := decodeSettingValue(field, expectedRaw)
		if message != "" {
			return nil, nil, errors.New("undo contains an invalid expected value")
		}
		previous, message := decodeSettingValue(field, previousRaw)
		if message != "" {
			return nil, nil, errors.New("undo contains an invalid previous value")
		}
		if !reflect.DeepEqual(field.Value, expected) {
			skipped = append(skipped, key)
			continue
		}
		updates[key] = previous
	}
	sort.Strings(skipped)
	return updates, skipped, nil
}

func (p *Panel) handleSecurityPresetUndo(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok || !requireWritable(w, access) {
		return
	}
	if db.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "database_unavailable", "security presets are temporarily unavailable")
		return
	}
	presetID, ok := parseSecurityPresetID(w, r)
	if !ok {
		return
	}
	_, presetChanges, ok := p.loadOwnedSecurityPreset(w, r, access.ChatID, session.User.ID, presetID)
	if !ok {
		return
	}
	var body securityPresetUndoPayload
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_undo", "undo needs matching before and expected settings")
		return
	}
	current := settingsIndex(panelSettings(r.Context(), access))
	updates, skipped, err := securityPresetUndoChanges(body, presetChanges, current)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_undo", err.Error())
		return
	}
	if len(updates) == 0 {
		writeJSON(w, http.StatusOK, securityPresetUndoResponse{Saved: []string{}, Skipped: skipped, Failed: map[string]string{}, Modules: panelSettings(r.Context(), access).Modules})
		return
	}
	input := chatsettings.WriteContext{Context: r.Context(), ChatID: access.ChatID, Title: access.Title, Bot: p.bot}
	rawChanges, err := rawSettingChanges(updates)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_undo", "undo values could not be encoded")
		return
	}
	if _, fieldErrors := validateSettingsChanges(input, rawChanges, current); len(fieldErrors) > 0 {
		writeJSON(w, http.StatusConflict, settingsPatchResponse{
			Error:  &apiError{Code: "undo_no_longer_valid", Message: "the previous values no longer pass current settings validation"},
			Errors: fieldErrors,
		})
		return
	}
	if !p.requirePermission(w, r, access, session.User.ID, settingsPermission(updates)) {
		return
	}
	saved, failed := applySettingsChanges(input, updates)
	updated := panelSettings(r.Context(), access)
	response := securityPresetUndoResponse{Saved: saved, Skipped: skipped, Failed: failed, Modules: updated.Modules}
	if len(failed) > 0 {
		response.Error = &apiError{Code: "partial_failure", Message: "some previous settings could not be restored"}
		writeJSON(w, http.StatusInternalServerError, response)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

// rawSettingChanges re-encodes typed values so the declaration validator used
// by the regular settings endpoint remains the single validation authority.
func rawSettingChanges(values map[string]any) (map[string]json.RawMessage, error) {
	changes := make(map[string]json.RawMessage, len(values))
	for key, value := range values {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("encode setting %s: %w", key, err)
		}
		changes[key] = encoded
	}
	return changes, nil
}

func parseSecurityPresetID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("presetID"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid_preset_id", "preset ID must be a positive integer")
		return 0, false
	}
	return id, true
}
