CREATE TABLE IF NOT EXISTS users(
    id             BIGSERIAL PRIMARY KEY,
    login          VARCHAR(50)  NOT NULL UNIQUE,
    password_hash  VARCHAR(255) NOT NULL,
    points_balance INTEGER      NOT NULL DEFAULT 0,
    timezone       VARCHAR(50)  NOT NULL DEFAULT 'UTC',
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
    -- updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
);