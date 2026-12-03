-- Keep existing groups' effective default (Goodbye ON) while changing
-- the default for groups created after this migration to OFF.
-- Existing greeting rows are never modified.
INSERT INTO greetings (chat_id, goodbye_enabled)
SELECT chat_id, TRUE
FROM chats
ON CONFLICT (chat_id) DO NOTHING;

ALTER TABLE greetings
    ALTER COLUMN goodbye_enabled SET DEFAULT FALSE;
