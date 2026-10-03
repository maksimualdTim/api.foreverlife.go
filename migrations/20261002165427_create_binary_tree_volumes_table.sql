-- +goose Up
CREATE TABLE binary_tree_volumes (
    user_id BIGINT PRIMARY KEY,

    left_volume_without_upgrade NUMERIC(18,2) NOT NULL DEFAULT 0,
    right_volume_without_upgrade NUMERIC(18,2) NOT NULL DEFAULT 0,

    left_volume_with_upgrade NUMERIC(18,2) NOT NULL DEFAULT 0,
    right_volume_with_upgrade NUMERIC(18,2) NOT NULL DEFAULT 0,

    consumed_volume_without_upgrade NUMERIC(18,2) NOT NULL DEFAULT 0,

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT binary_tree_volumes_user_fk
        FOREIGN KEY (user_id)
        REFERENCES binary_tree_nodes(user_id)
        ON DELETE CASCADE,

    CONSTRAINT binary_tree_volumes_non_negative_check
        CHECK (
            left_volume_without_upgrade >= 0
            AND right_volume_without_upgrade >= 0
            AND left_volume_with_upgrade >= 0
            AND right_volume_with_upgrade >= 0
            AND consumed_volume_without_upgrade >= 0
        )
);

-- +goose Down
DROP TABLE IF EXISTS binary_tree_volumes;