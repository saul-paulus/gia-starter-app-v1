-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE refresh_tokens (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- +migrate StatementEnd

-- +migrate StatementBegin
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
-- +migrate StatementEnd

-- +migrate StatementBegin
CREATE TABLE revoked_access_tokens (
    jti VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- +migrate StatementEnd

-- +migrate StatementBegin
CREATE INDEX idx_revoked_access_tokens_expires_at ON revoked_access_tokens(expires_at);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE revoked_access_tokens;
-- +migrate StatementEnd

-- +migrate StatementBegin
DROP TABLE refresh_tokens;
-- +migrate StatementEnd
