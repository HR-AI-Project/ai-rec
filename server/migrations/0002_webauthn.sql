ALTER TABLE passkeys
    ADD COLUMN IF NOT EXISTS aaguid BYTEA,
    ADD COLUMN IF NOT EXISTS last_used_at TIMESTAMPTZ;

ALTER TABLE pre_auth_sessions
    ADD COLUMN IF NOT EXISTS webauthn_session JSONB;

CREATE UNIQUE INDEX IF NOT EXISTS idx_passkeys_credential_id
    ON passkeys(credential);
