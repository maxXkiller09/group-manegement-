CREATE TABLE IF NOT EXISTS custom_presets (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL REFERENCES chats(chat_id) ON DELETE CASCADE,
    owner_user_id BIGINT NOT NULL,
    name VARCHAR(32) NOT NULL,
    values_json JSONB NOT NULL CHECK (jsonb_typeof(values_json) = 'object'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT custom_presets_owner_name_unique UNIQUE (chat_id, owner_user_id, name)
);

CREATE INDEX IF NOT EXISTS idx_custom_presets_chat_owner_created
    ON custom_presets (chat_id, owner_user_id, created_at, id);
