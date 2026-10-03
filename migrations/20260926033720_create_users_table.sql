-- +goose Up

CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    public_id VARCHAR(8) UNIQUE,

    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,

    phone VARCHAR(32) NOT NULL,
    password_hash TEXT NOT NULL,

    sponsor_id BIGINT NULL,

    balance NUMERIC(18,2) NOT NULL DEFAULT 0,

    telegram_user_id BIGINT NULL,
    telegram_username VARCHAR(255) NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    role VARCHAR(20) NOT NULL DEFAULT 'partner',

    phone_verified_at TIMESTAMPTZ NULL,
    activated_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,

    CONSTRAINT users_public_id_unique
        UNIQUE (public_id),

    CONSTRAINT users_phone_unique
        UNIQUE (phone),

    CONSTRAINT users_telegram_user_id_unique
        UNIQUE (telegram_user_id),

    CONSTRAINT users_sponsor_id_fk
        FOREIGN KEY (sponsor_id)
        REFERENCES users(id)
        ON DELETE RESTRICT,

    CONSTRAINT users_status_check
        CHECK (status IN ('pending', 'active', 'blocked')),

    CONSTRAINT users_role_check
        CHECK (
            role IN (
                'partner',
                'admin',
                'storekeeper',
                'manager',
                'accountant'
            )
        )
);

CREATE INDEX users_sponsor_id_idx
    ON users(sponsor_id);

CREATE INDEX users_status_idx
    ON users(status);

CREATE INDEX users_role_idx
    ON users(role);

-- +goose Down

DROP TABLE IF EXISTS users;