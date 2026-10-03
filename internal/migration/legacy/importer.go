package legacy

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const legacyPartnerGroup = 1

type userMapping map[int64]int64

type Logger interface {
	Printf(format string, v ...any)
}

type Importer struct {
	legacyDB *sql.DB
	targetDB *sql.DB
	logger   Logger
}

func NewImporter(
	legacyDB *sql.DB,
	targetDB *sql.DB,
	logger Logger,
) *Importer {
	return &Importer{
		legacyDB: legacyDB,
		targetDB: targetDB,
		logger:   logger,
	}
}

type Report struct {
	UsersUpdated          int
	TreeNodes             int
	Roots                 int
	TotalOwnUpgradeVolume decimal.Decimal
}

type legacyUser struct {
	ID int64

	Key   int64
	Group int

	FirstName string
	LastName  string
	Phone     string

	PasswordHash string

	TelegramUserID string

	Banned bool

	SponsorKey int64

	RegisteredAt int64

	Balance                      decimal.Decimal
	ConsumedVolumeWithoutUpgrade decimal.Decimal

	LeftKey  int64
	RightKey int64

	VIPID int64
}

type treeNode struct {
	Legacy legacyUser

	TargetUserID int64

	ParentKey int64
	Position  string

	OwnUpgradeVolume decimal.Decimal

	LeftUpgradeVolume  decimal.Decimal
	RightUpgradeVolume decimal.Decimal

	SubtreeUpgradeVolume decimal.Decimal
}

type packageInfo struct {
	ID     int64
	Name   string
	Volume decimal.Decimal
}

func (i *Importer) Run(
	ctx context.Context,
) (*Report, error) {
	i.logger.Printf("loading legacy packages")

	packages, err := i.loadPackages(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"load legacy packages: %w",
			err,
		)
	}

	i.logger.Printf("loading legacy users")

	legacyUsers, err := i.loadUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"load legacy users: %w",
			err,
		)
	}

	i.logger.Printf(
		"loaded %d legacy users",
		len(legacyUsers),
	)

	legacyRanks, err := i.loadRanks(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"load legacy ranks: %w",
			err,
		)
	}

	i.logger.Printf(
		"loaded %d legacy ranks",
		len(legacyRanks),
	)

	tx, err := i.targetDB.BeginTx(
		ctx,
		&sql.TxOptions{
			Isolation: sql.LevelSerializable,
		},
	)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := ensureTargetEmpty(
		ctx,
		tx,
	); err != nil {
		return nil, err
	}

	i.logger.Printf("importing users")

	mapping, err := i.importUsers(
		ctx,
		tx,
		legacyUsers,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"import users: %w",
			err,
		)
	}

	i.logger.Printf("importing sponsors")

	if err := i.importSponsors(
		ctx,
		tx,
		legacyUsers,
		mapping,
	); err != nil {
		return nil, fmt.Errorf(
			"import sponsors: %w",
			err,
		)
	}

	i.logger.Printf("importing ranks")

	if err := i.importRanks(
		ctx,
		tx,
		legacyRanks,
		mapping,
	); err != nil {
		return nil, fmt.Errorf(
			"import ranks: %w",
			err,
		)
	}

	i.logger.Printf("building binary tree")

	nodes, err := buildTree(
		legacyUsers,
		mapping,
		packages,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"build tree: %w",
			err,
		)
	}

	if err := calculateVolumes(nodes); err != nil {
		return nil, fmt.Errorf(
			"calculate upgrade volumes: %w",
			err,
		)
	}

	if err := i.persistTree(
		ctx,
		tx,
		nodes,
	); err != nil {
		return nil, fmt.Errorf(
			"persist binary tree: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	report := buildReport(nodes)

	report.UsersUpdated = len(legacyUsers)

	return report, nil
}

func (i *Importer) loadPackages(
	ctx context.Context,
) (map[int64]packageInfo, error) {
	rows, err := i.legacyDB.QueryContext(
		ctx,
		`
		SELECT
			id,
			name,
			CAST(sum AS CHAR)
		FROM bolimlarga
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64]packageInfo)

	for rows.Next() {
		var (
			id        int64
			name      string
			volumeRaw string
		)

		if err := rows.Scan(
			&id,
			&name,
			&volumeRaw,
		); err != nil {
			return nil, err
		}

		volume, err := decimal.NewFromString(
			strings.TrimSpace(volumeRaw),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid package volume: package_id=%d value=%q: %w",
				id,
				volumeRaw,
				err,
			)
		}

		if volume.IsNegative() {
			return nil, fmt.Errorf(
				"negative package volume: package_id=%d volume=%s",
				id,
				volume,
			)
		}

		result[id] = packageInfo{
			ID:     id,
			Name:   name,
			Volume: volume,
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (i *Importer) loadUsers(
	ctx context.Context,
) ([]legacyUser, error) {
	rows, err := i.legacyDB.QueryContext(
		ctx,
		`
		SELECT
			id,
			`+"`key`"+`,
			`+"`group`"+`,

			COALESCE(username, ''),
			COALESCE(userfam, ''),
			COALESCE(login, ''),
			COALESCE(password, ''),
			COALESCE(id_telegram, '0'),

			COALESCE(ban, 1),
			COALESCE(ref, 0),
			COALESCE(reg_date, 0),

			COALESCE(CAST(sum AS CHAR), '0'),

			COALESCE(CAST(chap AS CHAR), '0'),
			COALESCE(CAST(ong AS CHAR), '0'),

			COALESCE(CAST(chap_w AS CHAR), '0'),

			COALESCE(vip, '0')

		FROM users
		WHERE `+"`key`"+` > 0
		ORDER BY id
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]legacyUser, 0, 20_000)

	seenKeys := make(map[int64]int64)

	for rows.Next() {
		var (
			user legacyUser

			ban int

			balanceRaw  string
			leftRaw     string
			rightRaw    string
			consumedRaw string
			vipRaw      string
		)

		if err := rows.Scan(
			&user.ID,
			&user.Key,
			&user.Group,

			&user.FirstName,
			&user.LastName,
			&user.Phone,
			&user.PasswordHash,
			&user.TelegramUserID,

			&ban,
			&user.SponsorKey,
			&user.RegisteredAt,

			&balanceRaw,

			&leftRaw,
			&rightRaw,

			&consumedRaw,

			&vipRaw,
		); err != nil {
			return nil, err
		}

		if user.Key <= 0 {
			return nil, fmt.Errorf(
				"legacy user has invalid key: id=%d key=%d",
				user.ID,
				user.Key,
			)
		}

		if previousID, exists := seenKeys[user.Key]; exists {
			return nil, fmt.Errorf(
				"duplicate legacy key=%d users=%d,%d",
				user.Key,
				previousID,
				user.ID,
			)
		}

		seenKeys[user.Key] = user.ID

		user.FirstName = strings.TrimSpace(user.FirstName)
		user.LastName = strings.TrimSpace(user.LastName)
		user.Phone = strings.TrimSpace(user.Phone)

		user.Banned = ban != 1

		balance, err := decimal.NewFromString(
			strings.TrimSpace(balanceRaw),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid balance: user_id=%d key=%d value=%q: %w",
				user.ID,
				user.Key,
				balanceRaw,
				err,
			)
		}

		user.Balance = balance

		user.LeftKey, err = parseLegacyKey(leftRaw)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid chap: key=%d: %w",
				user.Key,
				err,
			)
		}

		user.RightKey, err = parseLegacyKey(rightRaw)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid ong: key=%d: %w",
				user.Key,
				err,
			)
		}

		user.ConsumedVolumeWithoutUpgrade, err =
			decimal.NewFromString(
				strings.TrimSpace(consumedRaw),
			)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid chap_w: key=%d value=%q: %w",
				user.Key,
				consumedRaw,
				err,
			)
		}

		user.VIPID, err = parseLegacyInteger(vipRaw)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid vip: key=%d value=%q: %w",
				user.Key,
				vipRaw,
				err,
			)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func legacyRole(group int) (string, error) {
	switch group {
	case 1:
		return "partner", nil

	case 3:
		return "accountant", nil

	case 4:
		return "manager", nil

	case 5:
		return "storekeeper", nil

	case 6:
		return "admin", nil

	default:
		return "", fmt.Errorf(
			"unsupported legacy user group: %d",
			group,
		)
	}
}

func (i *Importer) importUsers(
	ctx context.Context,
	tx *sql.Tx,
	users []legacyUser,
) (userMapping, error) {
	stmt, err := tx.PrepareContext(
		ctx,
		`
		INSERT INTO users (
			public_id,

			first_name,
			last_name,

			phone,
			password_hash,

			role,
			status,

			telegram_user_id,

			balance,

			activated_at,
			created_at,
			updated_at
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10,
			$10,
			NOW()
		)
		RETURNING id
		`,
	)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	mapping := make(userMapping, len(users))

	for _, legacyUser := range users {
		role, err := legacyRole(legacyUser.Group)
		if err != nil {
			return nil, fmt.Errorf(
				"legacy user key=%d: %w",
				legacyUser.Key,
				err,
			)
		}

		publicID := strconv.FormatInt(
			legacyUser.Key,
			10,
		)

		if len(publicID) > 8 {
			return nil, fmt.Errorf(
				"legacy public id exceeds VARCHAR(8): key=%d",
				legacyUser.Key,
			)
		}

		status := "active"

		if legacyUser.Banned {
			status = "blocked"
		}

		passwordHash := legacyPasswordHash(
			legacyUser.PasswordHash,
		)

		activatedAt := legacyTimestamp(
			legacyUser.RegisteredAt,
		)

		var targetUserID int64

		err = stmt.QueryRowContext(
			ctx,
			publicID,
			legacyUser.FirstName,
			legacyUser.LastName,
			"+"+legacyUser.Phone,
			passwordHash,
			role,
			status,
			nil, //in legacy there was a problem. parent partner tells otp code for referals
			legacyUser.Balance,
			activatedAt,
		).Scan(&targetUserID)
		if err != nil {
			return nil, fmt.Errorf(
				"insert legacy user: legacy_id=%d key=%d phone=%q: %w",
				legacyUser.ID,
				legacyUser.Key,
				legacyUser.Phone,
				err,
			)
		}

		mapping[legacyUser.Key] = targetUserID
	}

	return mapping, nil
}

func legacyPasswordHash(
	hash string,
) string {
	return "$legacy$" + hash
}

func legacyTimestamp(
	value int64,
) time.Time {
	if value <= 0 {
		return time.Now()
	}

	return time.Unix(value, 0)
}

func (i *Importer) importSponsors(
	ctx context.Context,
	tx *sql.Tx,
	users []legacyUser,
	mapping userMapping,
) error {
	stmt, err := tx.PrepareContext(
		ctx,
		`
		UPDATE users
		SET
			sponsor_id = $2,
			updated_at = NOW()
		WHERE id = $1
		`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, legacyUser := range users {
		if legacyUser.SponsorKey <= 0 {
			continue
		}

		userID, ok := mapping[legacyUser.Key]
		if !ok {
			return fmt.Errorf(
				"user mapping not found: key=%d",
				legacyUser.Key,
			)
		}

		sponsorID, ok := mapping[legacyUser.SponsorKey]
		if !ok {
			return fmt.Errorf(
				"sponsor mapping not found: user_key=%d sponsor_key=%d",
				legacyUser.Key,
				legacyUser.SponsorKey,
			)
		}

		if userID == sponsorID {
			return fmt.Errorf(
				"user references itself as sponsor: key=%d",
				legacyUser.Key,
			)
		}

		if _, err := stmt.ExecContext(
			ctx,
			userID,
			sponsorID,
		); err != nil {
			return fmt.Errorf(
				"update sponsor: user_key=%d sponsor_key=%d: %w",
				legacyUser.Key,
				legacyUser.SponsorKey,
				err,
			)
		}
	}

	return nil
}

func buildTree(
	users []legacyUser,
	mapping userMapping,
	packages map[int64]packageInfo,
) (map[int64]*treeNode, error) {
	nodes := make(map[int64]*treeNode)

	var missingTargets []int64

	for _, user := range users {
		if user.Group != legacyPartnerGroup {
			continue
		}

		targetUserID, ok := mapping[user.Key]
		if !ok {
			return nil, fmt.Errorf(
				"target user mapping not found: legacy_key=%d",
				user.Key,
			)
		}

		ownVolume := decimal.Zero

		if user.VIPID > 0 {
			pkg, ok := packages[user.VIPID]
			if !ok {
				return nil, fmt.Errorf(
					"package not found: user_key=%d vip=%d",
					user.Key,
					user.VIPID,
				)
			}

			ownVolume = pkg.Volume
		}

		nodes[user.Key] = &treeNode{
			Legacy: user,

			TargetUserID: targetUserID,

			OwnUpgradeVolume: ownVolume,
		}
	}

	if len(missingTargets) > 0 {
		return nil, fmt.Errorf(
			"%d legacy partners are missing in target users table; examples: %v",
			len(missingTargets),
			firstInt64Values(
				missingTargets,
				20,
			),
		)
	}

	for _, node := range nodes {
		if node.Legacy.LeftKey > 0 {
			if err := attachChild(
				nodes,
				node.Legacy.Key,
				node.Legacy.LeftKey,
				"left",
			); err != nil {
				return nil, err
			}
		}

		if node.Legacy.RightKey > 0 {
			if err := attachChild(
				nodes,
				node.Legacy.Key,
				node.Legacy.RightKey,
				"right",
			); err != nil {
				return nil, err
			}
		}
	}

	return nodes, nil
}

func attachChild(
	nodes map[int64]*treeNode,
	parentKey int64,
	childKey int64,
	position string,
) error {
	if parentKey == childKey {
		return fmt.Errorf(
			"self reference: user_key=%d position=%s",
			parentKey,
			position,
		)
	}

	child, ok := nodes[childKey]
	if !ok {
		return fmt.Errorf(
			"binary child not found: parent_key=%d child_key=%d position=%s",
			parentKey,
			childKey,
			position,
		)
	}

	if child.ParentKey != 0 {
		return fmt.Errorf(
			"binary node has multiple parents: child_key=%d existing_parent=%d new_parent=%d",
			childKey,
			child.ParentKey,
			parentKey,
		)
	}

	child.ParentKey = parentKey
	child.Position = position

	return nil
}

func calculateVolumes(
	nodes map[int64]*treeNode,
) error {
	const (
		unvisited = 0
		visiting  = 1
		done      = 2
	)

	state := make(map[int64]uint8)

	var calculate func(key int64) (decimal.Decimal, error)

	calculate = func(
		key int64,
	) (decimal.Decimal, error) {
		node, ok := nodes[key]
		if !ok {
			return decimal.Zero, fmt.Errorf(
				"tree node not found: key=%d",
				key,
			)
		}

		switch state[key] {
		case visiting:
			return decimal.Zero, fmt.Errorf(
				"cycle detected at user_key=%d",
				key,
			)

		case done:
			return node.SubtreeUpgradeVolume, nil
		}

		state[key] = visiting

		leftVolume := decimal.Zero
		rightVolume := decimal.Zero

		if node.Legacy.LeftKey > 0 {
			value, err := calculate(
				node.Legacy.LeftKey,
			)
			if err != nil {
				return decimal.Zero, err
			}

			leftVolume = value
		}

		if node.Legacy.RightKey > 0 {
			value, err := calculate(
				node.Legacy.RightKey,
			)
			if err != nil {
				return decimal.Zero, err
			}

			rightVolume = value
		}

		node.LeftUpgradeVolume = leftVolume
		node.RightUpgradeVolume = rightVolume

		node.SubtreeUpgradeVolume =
			node.OwnUpgradeVolume.
				Add(leftVolume).
				Add(rightVolume)

		state[key] = done

		return node.SubtreeUpgradeVolume, nil
	}

	for key := range nodes {
		if _, err := calculate(key); err != nil {
			return err
		}
	}

	return nil
}

func ensureTargetEmpty(
	ctx context.Context,
	tx *sql.Tx,
) error {
	tables := []string{
		"user_rank_history",
		"binary_tree_volumes",
		"binary_tree_nodes",
		"users",
	}

	for _, table := range tables {
		var exists bool

		query := fmt.Sprintf(
			`
			SELECT EXISTS (
				SELECT 1
				FROM %s
				LIMIT 1
			)
			`,
			table,
		)

		if err := tx.QueryRowContext(
			ctx,
			query,
		).Scan(&exists); err != nil {
			return fmt.Errorf(
				"check target table %s: %w",
				table,
				err,
			)
		}

		if exists {
			return fmt.Errorf(
				"target table %s is not empty; refusing legacy import",
				table,
			)
		}
	}

	return nil
}

func buildReport(
	nodes map[int64]*treeNode,
) *Report {
	report := &Report{
		TreeNodes: len(nodes),
	}

	for _, node := range nodes {
		if node.ParentKey == 0 {
			report.Roots++
		}

		report.TotalOwnUpgradeVolume =
			report.TotalOwnUpgradeVolume.Add(
				node.OwnUpgradeVolume,
			)
	}

	return report
}

func parseLegacyKey(
	raw string,
) (int64, error) {
	raw = strings.TrimSpace(raw)

	if raw == "" || raw == "0" {
		return 0, nil
	}

	value, err := decimal.NewFromString(raw)
	if err != nil {
		return 0, err
	}

	if value.IsNegative() {
		return 0, fmt.Errorf(
			"negative key: %s",
			value,
		)
	}

	truncated := value.Truncate(0)

	if !value.Equal(truncated) {
		return 0, fmt.Errorf(
			"fractional key: %s",
			value,
		)
	}

	return strconv.ParseInt(
		truncated.StringFixed(0),
		10,
		64,
	)
}

func parseLegacyInteger(
	raw string,
) (int64, error) {
	raw = strings.TrimSpace(raw)

	if raw == "" || raw == "0" {
		return 0, nil
	}

	return strconv.ParseInt(
		raw,
		10,
		64,
	)
}

func firstInt64Values(
	values []int64,
	limit int,
) []int64 {
	if len(values) <= limit {
		return values
	}

	return values[:limit]
}

// Compile-time check that Logger is intentionally tiny.
// log.Logger satisfies it.
var _ Logger = (*discardLogger)(nil)

type discardLogger struct{}

func (*discardLogger) Printf(
	string,
	...any,
) {
}

var _ io.Writer = (*discardWriter)(nil)

type discardWriter struct{}

func (*discardWriter) Write(
	p []byte,
) (int, error) {
	return len(p), nil
}

func (i *Importer) persistTree(
	ctx context.Context,
	tx *sql.Tx,
	nodes map[int64]*treeNode,
) error {
	insertNodeStmt, err := tx.PrepareContext(
		ctx,
		`
		INSERT INTO binary_tree_nodes (
			user_id
		)
		VALUES ($1)
		`,
	)
	if err != nil {
		return err
	}
	defer insertNodeStmt.Close()

	updateNodeStmt, err := tx.PrepareContext(
		ctx,
		`
		UPDATE binary_tree_nodes
		SET
			parent_user_id = $2,
			position = $3,
			updated_at = NOW()
		WHERE user_id = $1
		`,
	)
	if err != nil {
		return err
	}
	defer updateNodeStmt.Close()

	insertVolumeStmt, err := tx.PrepareContext(
		ctx,
		`
		INSERT INTO binary_tree_volumes (
			user_id,

			left_volume_without_upgrade,
			right_volume_without_upgrade,

			left_volume_with_upgrade,
			right_volume_with_upgrade,

			consumed_volume_without_upgrade
		)
		VALUES (
			$1,

			0,
			0,

			$2,
			$3,

			$4
		)
		`,
	)
	if err != nil {
		return err
	}
	defer insertVolumeStmt.Close()

	// First create all tree nodes without parents.
	//
	// This ensures that all referenced parent rows already exist
	// before parent_user_id is assigned.
	for _, node := range nodes {
		if _, err := insertNodeStmt.ExecContext(
			ctx,
			node.TargetUserID,
		); err != nil {
			return fmt.Errorf(
				"insert binary node: legacy_key=%d target_user_id=%d: %w",
				node.Legacy.Key,
				node.TargetUserID,
				err,
			)
		}
	}

	// Assign parents and positions.
	for _, node := range nodes {
		if node.ParentKey == 0 {
			continue
		}

		parent, ok := nodes[node.ParentKey]
		if !ok {
			return fmt.Errorf(
				"parent node not found: child_key=%d parent_key=%d",
				node.Legacy.Key,
				node.ParentKey,
			)
		}

		result, err := updateNodeStmt.ExecContext(
			ctx,
			node.TargetUserID,
			parent.TargetUserID,
			node.Position,
		)
		if err != nil {
			return fmt.Errorf(
				"update binary node: child_key=%d parent_key=%d position=%s: %w",
				node.Legacy.Key,
				node.ParentKey,
				node.Position,
				err,
			)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return err
		}

		if rowsAffected != 1 {
			return fmt.Errorf(
				"unexpected binary node update count: child_key=%d rows=%d",
				node.Legacy.Key,
				rowsAffected,
			)
		}
	}

	// Persist calculated volumes.
	for _, node := range nodes {
		if _, err := insertVolumeStmt.ExecContext(
			ctx,

			node.TargetUserID,

			node.LeftUpgradeVolume,
			node.RightUpgradeVolume,

			node.Legacy.ConsumedVolumeWithoutUpgrade,
		); err != nil {
			return fmt.Errorf(
				"insert binary volume: legacy_key=%d target_user_id=%d: %w",
				node.Legacy.Key,
				node.TargetUserID,
				err,
			)
		}
	}

	return nil
}

func (i *Importer) importRanks(
	ctx context.Context,
	tx *sql.Tx,
	ranks []legacyRank,
	mapping userMapping,
) error {
	stmt, err := tx.PrepareContext(
		ctx,
		`
		INSERT INTO user_rank_history (
			user_id,
			rank,
			awarded_at
		)
		VALUES (
			$1,
			$2,
			$3
		)
		`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, legacyRank := range ranks {
		userID, ok := mapping[legacyRank.LegacyUserKey]
		if !ok {
			return fmt.Errorf(
				"user mapping not found for rank: legacy_key=%d",
				legacyRank.LegacyUserKey,
			)
		}

		awardedAt := time.Unix(
			legacyRank.AwardedAt,
			0,
		)

		if _, err := stmt.ExecContext(
			ctx,
			userID,
			legacyRank.Rank,
			awardedAt,
		); err != nil {
			return fmt.Errorf(
				"insert rank: legacy_key=%d rank=%d: %w",
				legacyRank.LegacyUserKey,
				legacyRank.Rank,
				err,
			)
		}
	}

	return nil
}

type legacyRank struct {
	LegacyUserKey int64
	Rank          int16
	AwardedAt     int64
}

func (i *Importer) loadRanks(
	ctx context.Context,
) ([]legacyRank, error) {
	rows, err := i.legacyDB.QueryContext(
		ctx,
		`
		SELECT
			ranked.user_key,
			ranked.rank,
			ranked.awarded_at
		FROM (
			SELECT
				u.`+"`key`"+` AS user_key,
				urh.rank,
				urh.awarded_at,

				ROW_NUMBER() OVER (
					PARTITION BY urh.user_id
					ORDER BY
						urh.awarded_at DESC,
						urh.id DESC
				) AS row_num

			FROM user_rank_history urh

			INNER JOIN users u
				ON u.id = urh.user_id

			WHERE u.`+"`key`"+` > 0
		) ranked

		WHERE ranked.row_num = 1
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []legacyRank

	for rows.Next() {
		var rank legacyRank

		if err := rows.Scan(
			&rank.LegacyUserKey,
			&rank.Rank,
			&rank.AwardedAt,
		); err != nil {
			return nil, err
		}

		if rank.Rank < -1 || rank.Rank > 9 {
			return nil, fmt.Errorf(
				"invalid legacy rank: user_key=%d rank=%d",
				rank.LegacyUserKey,
				rank.Rank,
			)
		}

		result = append(
			result,
			rank,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
