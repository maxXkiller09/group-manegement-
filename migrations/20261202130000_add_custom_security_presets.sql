CREATE TABLE IF NOT EXISTS security_presets (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL REFERENCES chats(chat_id) ON DELETE CASCADE,
    creator_user_id BIGINT NOT NULL,
    name VARCHAR(32) NOT NULL,
    changes JSONB NOT NULL CHECK (jsonb_typeof(changes) = 'object'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT security_presets_creator_name_unique UNIQUE (chat_id, creator_user_id, name)
);

CREATE INDEX IF NOT EXISTS idx_security_presets_chat_creator_created
    ON security_presets (chat_id, creator_user_id, created_at, id);
