-- +goose Up

CREATE TABLE binary_tree_nodes (
    user_id BIGINT PRIMARY KEY,

    parent_user_id BIGINT NULL,
    position VARCHAR(5) NULL,

    placed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT binary_tree_nodes_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE RESTRICT,

    CONSTRAINT binary_tree_nodes_parent_fk
        FOREIGN KEY (parent_user_id)
        REFERENCES binary_tree_nodes(user_id)
        ON DELETE RESTRICT
        DEFERRABLE INITIALLY IMMEDIATE,

    CONSTRAINT binary_tree_nodes_not_self_parent
        CHECK (
            parent_user_id IS NULL
            OR parent_user_id <> user_id
        ),

    CONSTRAINT binary_tree_nodes_position_check
        CHECK (
            (
                parent_user_id IS NULL
                AND position IS NULL
            )
            OR
            (
                parent_user_id IS NOT NULL
                AND position IN ('left', 'right')
            )
        ),

    CONSTRAINT binary_tree_nodes_parent_position_unique
        UNIQUE (parent_user_id, position)
);

CREATE INDEX binary_tree_nodes_parent_idx
    ON binary_tree_nodes(parent_user_id);


-- +goose Down

DROP TABLE IF EXISTS binary_tree_nodes;