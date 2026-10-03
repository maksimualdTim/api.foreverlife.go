-- +goose Up

CREATE TABLE user_rank_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,
    rank SMALLINT NOT NULL,

    awarded_at TIMESTAMPTZ NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT user_rank_history_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT user_rank_history_rank_check
        CHECK (rank BETWEEN -1 AND 9)
);

CREATE INDEX user_rank_history_user_awarded_idx
    ON user_rank_history (
        user_id,
        awarded_at DESC,
        id DESC
    );

CREATE INDEX user_rank_history_rank_idx
    ON user_rank_history(rank);


-- +goose Down

DROP TABLE IF EXISTS user_rank_history;