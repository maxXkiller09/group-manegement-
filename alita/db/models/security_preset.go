package models

import (
	"encoding/json"
	"time"
)

// SecurityPreset is a private, per-creator security configuration saved for one chat.
type SecurityPreset struct {
	ID            int64           `gorm:"primaryKey;autoIncrement;column:id"`
	ChatID        int64           `gorm:"column:chat_id;uniqueIndex:idx_custom_presets_owner_name,priority:1"`
	CreatorUserID int64           `gorm:"column:owner_user_id;uniqueIndex:idx_custom_presets_owner_name,priority:2"`
	Name          string          `gorm:"column:name;size:32;uniqueIndex:idx_custom_presets_owner_name,priority:3"`
	Changes       json.RawMessage `gorm:"column:values_json;type:jsonb;serializer:json"`
	CreatedAt     time.Time       `gorm:"column:created_at"`
	UpdatedAt     time.Time       `gorm:"column:updated_at"`
}

func (SecurityPreset) TableName() string { return "custom_presets" }
