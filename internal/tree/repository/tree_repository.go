package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"api.foreverlire.pro/internal/database"
	"api.foreverlire.pro/internal/tree/model"
	"github.com/jackc/pgx/v5"
)

type treeRepository struct {
	db database.DBTX
}

func NewTreeRepository(
	db database.DBTX,
) *treeRepository {
	return &treeRepository{
		db: db,
	}
}

func (r *treeRepository) GetSubtree(
	ctx context.Context,
	ownerUserID int64,
	rootPublicID *string,
	maxDepth int,
) ([]model.TreeRow, error) {
	rows, err := r.db.Query(
		ctx,
		`
		WITH RECURSIVE accessible AS (
			SELECT
				btn.user_id,
				btn.parent_user_id
			FROM binary_tree_nodes btn
			WHERE btn.user_id = $1

			UNION ALL

			SELECT
				child.user_id,
				child.parent_user_id
			FROM binary_tree_nodes child
			INNER JOIN accessible parent
				ON child.parent_user_id = parent.user_id
		),

		selected_root AS (
			SELECT a.user_id
			FROM accessible a
			INNER JOIN users u
				ON u.id = a.user_id
			WHERE
				$2::text IS NULL
				AND a.user_id = $1

			UNION ALL

			SELECT a.user_id
			FROM accessible a
			INNER JOIN users u
				ON u.id = a.user_id
			WHERE
				$2::text IS NOT NULL
				AND u.public_id = $2

			LIMIT 1
		),

		tree AS (
			SELECT
				btn.user_id,
				btn.parent_user_id,
				btn.position,
				0 AS depth
			FROM binary_tree_nodes btn
			INNER JOIN selected_root root
				ON root.user_id = btn.user_id

			UNION ALL

			SELECT
				child.user_id,
				child.parent_user_id,
				child.position,
				tree.depth + 1
			FROM binary_tree_nodes child
			INNER JOIN tree
				ON child.parent_user_id = tree.user_id
			WHERE tree.depth < $3
		)

		SELECT
			tree.user_id,
			tree.parent_user_id,
			tree.position,
			tree.depth,

			u.public_id,
			u.first_name,
			u.last_name,

			sponsor.public_id,

			left_user.public_id,
			right_user.public_id,

			COALESCE(
				volumes.left_volume_with_upgrade,
				0
			)::double precision,

			COALESCE(
				volumes.right_volume_with_upgrade,
				0
			)::double precision,

			COALESCE(current_rank.rank, -1),

			u.created_at

		FROM tree

		INNER JOIN users u
			ON u.id = tree.user_id

		LEFT JOIN users sponsor
			ON sponsor.id = u.sponsor_id

		LEFT JOIN binary_tree_nodes left_node
			ON left_node.parent_user_id = tree.user_id
			AND left_node.position = 'left'

		LEFT JOIN users left_user
			ON left_user.id = left_node.user_id

		LEFT JOIN binary_tree_nodes right_node
			ON right_node.parent_user_id = tree.user_id
			AND right_node.position = 'right'

		LEFT JOIN users right_user
			ON right_user.id = right_node.user_id

		LEFT JOIN binary_tree_volumes volumes
			ON volumes.user_id = tree.user_id

		LEFT JOIN LATERAL (
			SELECT urh.rank
			FROM user_rank_history urh
			WHERE urh.user_id = tree.user_id
			ORDER BY
				urh.awarded_at DESC,
				urh.id DESC
			LIMIT 1
		) current_rank
			ON TRUE

		ORDER BY tree.depth, tree.user_id
		`,
		ownerUserID,
		rootPublicID,
		maxDepth,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query binary subtree: %w",
			err,
		)
	}
	defer rows.Close()

	var result []model.TreeRow

	for rows.Next() {
		var row model.TreeRow

		if err := rows.Scan(
			&row.UserID,
			&row.ParentUserID,
			&row.Position,
			&row.Depth,

			&row.PublicID,
			&row.FirstName,
			&row.LastName,

			&row.SponsorPublicID,

			&row.LeftBranchPublicID,
			&row.RightBranchPublicID,

			&row.LeftVolume,
			&row.RightVolume,

			&row.Rank,

			&row.RegisteredAt,
		); err != nil {
			return nil, fmt.Errorf(
				"scan binary subtree: %w",
				err,
			)
		}

		result = append(result, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate binary subtree: %w",
			err,
		)
	}

	return result, nil
}

var ErrTreeNodeNotFound = errors.New(
	"tree node not found",
)

func (r *treeRepository) SearchDownline(
	ctx context.Context,
	ownerUserID int64,
	query string,
	limit int,
) ([]model.TreeSearchResult, error) {
	rows, err := r.db.Query(
		ctx,
		`
		WITH RECURSIVE downline AS (
			SELECT
				child.user_id
			FROM binary_tree_nodes child
			WHERE child.parent_user_id = $1

			UNION ALL

			SELECT
				child.user_id
			FROM binary_tree_nodes child
			INNER JOIN downline parent
				ON child.parent_user_id = parent.user_id
		)

		SELECT
			u.public_id,
			u.first_name,
			u.last_name

		FROM downline d

		INNER JOIN users u
			ON u.id = d.user_id

		WHERE
			u.public_id ILIKE $2 || '%'

			OR (
				$3 <> ''
				AND REGEXP_REPLACE(
					u.phone,
					'[^0-9]',
					'',
					'g'
				) LIKE $3 || '%'
			)

			OR CONCAT_WS(
				' ',
				u.first_name,
				u.last_name
			) ILIKE '%' || $2 || '%'

			OR CONCAT_WS(
				' ',
				u.last_name,
				u.first_name
			) ILIKE '%' || $2 || '%'

		ORDER BY
			CASE
				WHEN u.public_id = $2 THEN 0
				WHEN u.phone = $3 THEN 1
				ELSE 2
			END,

			u.first_name,
			u.last_name

		LIMIT $4
		`,
		ownerUserID,
		query,
		onlyDigits(query),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"search tree downline: %w",
			err,
		)
	}
	defer rows.Close()

	results := make(
		[]model.TreeSearchResult,
		0,
	)

	for rows.Next() {
		var result model.TreeSearchResult

		if err := rows.Scan(
			&result.PublicID,
			&result.FirstName,
			&result.LastName,
		); err != nil {
			return nil, fmt.Errorf(
				"scan tree search result: %w",
				err,
			)
		}

		results = append(
			results,
			result,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate tree search: %w",
			err,
		)
	}

	return results, nil
}

func onlyDigits(value string) string {
	var builder strings.Builder

	for _, r := range value {
		if unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}

	return builder.String()
}

func (r *treeRepository) GetUpgradeVolumes(
	ctx context.Context,
	userID int64,
) (model.TreeVolumes, error) {
	var result model.TreeVolumes

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			COALESCE(
				left_volume_with_upgrade,
				0
			)::double precision,

			COALESCE(
				right_volume_with_upgrade,
				0
			)::double precision

		FROM binary_tree_volumes

		WHERE user_id = $1
		`,
		userID,
	).Scan(
		&result.Left,
		&result.Right,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.TreeVolumes{}, nil
	}

	if err != nil {
		return model.TreeVolumes{}, fmt.Errorf(
			"get binary volumes: %w",
			err,
		)
	}

	return result, nil
}

func (r *treeRepository) GetDirectPartners(
	ctx context.Context,
	userID int64,
) ([]model.DirectPartner, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			u.public_id,
			u.first_name,
			u.last_name,

			COALESCE(
				current_rank.rank,
				-1
			)

		FROM users u

		LEFT JOIN LATERAL (
			SELECT urh.rank

			FROM user_rank_history urh

			WHERE urh.user_id = u.id

			ORDER BY
				urh.awarded_at DESC,
				urh.id DESC

			LIMIT 1
		) current_rank
			ON TRUE

		WHERE u.sponsor_id = $1

		  AND u.deleted_at IS NULL

		ORDER BY
			current_rank.rank DESC NULLS LAST,
			u.first_name,
			u.last_name
		`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get direct partners: %w",
			err,
		)
	}
	defer rows.Close()

	var result []model.DirectPartner

	for rows.Next() {
		var partner model.DirectPartner

		if err := rows.Scan(
			&partner.PublicID,
			&partner.FirstName,
			&partner.LastName,
			&partner.Rank,
		); err != nil {
			return nil, fmt.Errorf(
				"scan direct partner: %w",
				err,
			)
		}

		result = append(
			result,
			partner,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate direct partners: %w",
			err,
		)
	}

	return result, nil
}

func (r *treeRepository) GetPersonalPartners(
	ctx context.Context,
	params model.PersonalPartnersParams,
) (*model.PersonalPartnersResult, error) {
	query := strings.TrimSpace(params.Query)
	digits := onlyDigits(query)

	const where = `
		u.sponsor_id = $1
		AND u.deleted_at IS NULL
		AND (
			$2 = ''

			OR u.public_id ILIKE $2 || '%'

			OR (
				$3 <> ''
				AND REGEXP_REPLACE(
					u.phone,
					'[^0-9]',
					'',
					'g'
				) LIKE $3 || '%'
			)

			OR CONCAT_WS(
				' ',
				u.first_name,
				u.last_name
			) ILIKE '%' || $2 || '%'

			OR CONCAT_WS(
				' ',
				u.last_name,
				u.first_name
			) ILIKE '%' || $2 || '%'
		)
	`

	var total int64

	err := r.db.QueryRow(
		ctx,
		`
		SELECT COUNT(*)
		FROM users u
		WHERE `+where,
		params.UserID,
		query,
		digits,
	).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf(
			"count personal partners: %w",
			err,
		)
	}

	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			u.public_id,
			u.first_name,
			u.last_name,
			u.created_at

		FROM users u

		WHERE `+where+`

		ORDER BY
			CASE
				WHEN u.public_id = $2 THEN 0

				WHEN $3 <> ''
					AND REGEXP_REPLACE(
						u.phone,
						'[^0-9]',
						'',
						'g'
					) = $3
					THEN 1

				ELSE 2
			END,

			u.created_at DESC,
			u.id DESC

		LIMIT $4
		OFFSET $5
		`,
		params.UserID,
		query,
		digits,
		params.Limit,
		params.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query personal partners: %w",
			err,
		)
	}
	defer rows.Close()

	items := make(
		[]model.PersonalPartner,
		0,
		params.Limit,
	)

	for rows.Next() {
		var partner model.PersonalPartner

		if err := rows.Scan(
			&partner.PublicID,
			&partner.FirstName,
			&partner.LastName,
			&partner.RegisteredAt,
		); err != nil {
			return nil, fmt.Errorf(
				"scan personal partner: %w",
				err,
			)
		}

		items = append(items, partner)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate personal partners: %w",
			err,
		)
	}

	return &model.PersonalPartnersResult{
		Items: items,
		Total: total,
	}, nil
}
