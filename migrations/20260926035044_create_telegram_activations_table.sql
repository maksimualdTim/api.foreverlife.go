-- +goose Up

CREATE TABLE telegram_activations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,
    telegram_user_id BIGINT,

    telegram_token_hash BYTEA NOT NULL,
    exchange_token_hash BYTEA NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,
    verified_at TIMESTAMPTZ NULL,
    consumed_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT telegram_activations_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT telegram_activations_telegram_token_unique
        UNIQUE (telegram_token_hash),

    CONSTRAINT telegram_activations_exchange_token_unique
        UNIQUE (exchange_token_hash)
);

CREATE INDEX telegram_activations_user_id_idx
    ON telegram_activations(user_id);

CREATE INDEX telegram_activations_expires_at_idx
    ON telegram_activations(expires_at);

CREATE INDEX telegram_activations_telegram_user_id_idx
    ON telegram_activations (telegram_user_id)
    WHERE verified_at IS NULL
    AND consumed_at IS NULL;

-- +goose Down

DROP TABLE IF EXISTS telegram_activations;