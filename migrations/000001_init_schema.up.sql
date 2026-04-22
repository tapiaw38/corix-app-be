CREATE TABLE IF NOT EXISTS user_profiles (
    id                  VARCHAR(36) PRIMARY KEY,
    user_id             VARCHAR(255) NOT NULL UNIQUE,
    email               VARCHAR(255) NOT NULL,
    first_name          VARCHAR(255) NOT NULL DEFAULT '',
    last_name           VARCHAR(255) NOT NULL DEFAULT '',
    is_blocked          BOOLEAN NOT NULL DEFAULT FALSE,
    blocked_reason      TEXT,
    credits             BIGINT NOT NULL DEFAULT 0,
    free_trial_ends_at  TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_profiles_user_id ON user_profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_user_profiles_is_blocked ON user_profiles(is_blocked);

CREATE TABLE IF NOT EXISTS credit_transactions (
    id                VARCHAR(36) PRIMARY KEY,
    user_profile_id   VARCHAR(36) NOT NULL REFERENCES user_profiles(id) ON DELETE CASCADE,
    amount            BIGINT NOT NULL,
    type              VARCHAR(10) NOT NULL CHECK (type IN ('add', 'use')),
    description       TEXT NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_credit_transactions_user_profile_id ON credit_transactions(user_profile_id);
