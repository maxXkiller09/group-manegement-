package panel

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/divkix/Alita_Robot/alita/db/locks"
	"github.com/divkix/Alita_Robot/alita/locktypes"
)

type panelLocksResponse struct {
	Types          []string    `json:"types"`
	Locked         []string    `json:"locked"`
	ReadOnly       bool        `json:"read_only"`
	ReadOnlyReason string      `json:"read_only_reason"`
	Rights         *chatRights `json:"rights"`
}

type locksPatchRequest struct {
	Changes map[string]json.RawMessage `json:"changes"`
}

type locksPatchResponse struct {
	Error  *apiError         `json:"error,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
	Saved  []string          `json:"saved"`
	Failed map[string]string `json:"failed"`
	Locked []string          `json:"locked,omitempty"`
}

// handleGetLocks returns the canonical lock type list and the chat's active
// locks. A member may inspect this state; only current admins may change it.
func (p *Panel) handleGetLocks(w http.ResponseWriter, r *http.Request) {
	_, access, ok := p.chatRequest(w, r)
	if !ok {
		return
	}

	current, err := locks.GetChatLocksCachedContext(r.Context(), access.ChatID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "locks_read_failed", "could not load this group's lock settings")
		return
	}

	locked := make([]string, 0, len(current))
	for key, enabled := range current {
		if enabled && locktypes.Contains(key) {
			locked = append(locked, key)
		}
	}
	slices.Sort(locked)

	readOnly := access.Role != RoleAdmin || !access.BotAdmin
	reason := ""
	if access.Role != RoleAdmin {
		reason = "not_admin"
	} else if !access.BotAdmin {
		reason = "bot_not_admin"
	}

	writeJSON(w, http.StatusOK, panelLocksResponse{
		Types: locktypes.All(), Locked: locked, ReadOnly: readOnly,
		ReadOnlyReason: reason, Rights: access.Rights,
	})
}

// handleUpdateLocks accepts only a typed map of registered lock names to
// booleans. It validates the whole request before rechecking current Telegram
// roles and before the first database write.
func (p *Panel) handleUpdateLocks(w http.ResponseWriter, r *http.Request) {
	session, access, ok := p.chatRequest(w, r)
	if !ok {
		return
	}
	if !requireWritable(w, access) {
		return
	}

	var body locksPatchRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "request body must contain a changes object")
		return
	}
	if len(body.Changes) == 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid_locks", "no lock changes were provided")
		return
	}

	updates := make(map[string]bool, len(body.Changes))
	fieldErrors := make(map[string]string)
	for key, raw := range body.Changes {
		if !locktypes.Contains(key) {
			fieldErrors[key] = "unknown lock type"
			continue
		}
		var value *bool
		if err := json.Unmarshal(raw, &value); err != nil || value == nil {
			fieldErrors[key] = "expected true or false"
			continue
		}
		updates[key] = *value
	}
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, locksPatchResponse{
			Error:  &apiError{Code: "invalid_locks", Message: "one or more lock changes are invalid"},
			Errors: fieldErrors,
			Saved:  []string{},
			Failed: map[string]string{},
		})
		return
	}

	// Locks are admin configuration, matching /lock and /unlock. Re-fetch
	// both Telegram members on every write; the access memo is not authority.
	if !p.requirePermission(w, r, access, session.User.ID, permNone) {
		return
	}

	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	saved := make([]string, 0, len(keys))
	failed := make(map[string]string)
	for _, key := range keys {
		if err := locks.UpdateLock(access.ChatID, key, updates[key]); err != nil {
			failed[key] = "database write failed"
			continue
		}
		saved = append(saved, key)
	}

	current, err := locks.GetChatLocksCachedContext(r.Context(), access.ChatID)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, locksPatchResponse{
			Error: &apiError{Code: "locks_readback_failed", Message: "lock writes were attempted but the updated state could not be reloaded"},
			Saved: saved, Failed: failed,
		})
		return
	}
	locked := make([]string, 0, len(current))
	for key, enabled := range current {
		if enabled && locktypes.Contains(key) {
			locked = append(locked, key)
		}
	}
	slices.Sort(locked)

	response := locksPatchResponse{Saved: saved, Failed: failed, Locked: locked}
	if len(failed) > 0 {
		response.Error = &apiError{Code: "partial_failure", Message: "some lock changes could not be saved"}
		writeJSON(w, http.StatusInternalServerError, response)
		return
	}
	writeJSON(w, http.StatusOK, response)
}
