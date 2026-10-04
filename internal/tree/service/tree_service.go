package service

import (
	"context"
	"fmt"
	"strings"

	"api.foreverlire.pro/internal/tree/model"
	"api.foreverlire.pro/internal/tree/repository"
)

type TreeRepository interface {
	GetSubtree(
		ctx context.Context,
		ownerUserID int64,
		rootPublicID *string,
		depth int,
	) ([]model.TreeRow, error)

	SearchDownline(
		ctx context.Context,
		ownerUserID int64,
		query string,
		limit int,
	) ([]model.TreeSearchResult, error)

	GetPersonalPartners(
		ctx context.Context,
		params model.PersonalPartnersParams,
	) (*model.PersonalPartnersResult, error)
}

type service struct {
	tree TreeRepository
}

func NewTreeService(
	tree TreeRepository,
) *service {
	return &service{
		tree: tree,
	}
}

const maxTreeDepth = 5

func (s *service) GetTree(
	ctx context.Context,
	currentUserID int64,
	publicID *string,
	depth int,
) (*model.PartnerTreeNode, error) {
	if depth < 0 {
		depth = model.DefaultTreeDepth
	}

	if depth > maxTreeDepth {
		depth = maxTreeDepth
	}

	rows, err := s.tree.GetSubtree(
		ctx,
		currentUserID,
		publicID,
		depth,
	)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, repository.ErrTreeNodeNotFound
	}

	return buildTreeResponse(
		rows,
		depth,
	)
}

func buildTreeResponse(
	rows []model.TreeRow,
	maxDepth int,
) (*model.PartnerTreeNode, error) {
	if len(rows) == 0 {
		return nil, repository.ErrTreeNodeNotFound
	}

	nodes := make(
		map[int64]*model.PartnerTreeNode,
		len(rows),
	)

	var rootID int64

	for _, row := range rows {
		node := &model.PartnerTreeNode{
			PublicID: row.PublicID,

			FirstName: row.FirstName,
			LastName:  row.LastName,

			SponsorPublicID: row.SponsorPublicID,

			LeftBranchPublicID: row.LeftBranchPublicID,

			RightBranchPublicID: row.RightBranchPublicID,

			LeftVolume:  row.LeftVolume,
			RightVolume: row.RightVolume,

			PackageName: nil,

			RegisteredAt: &row.RegisteredAt,

			Status: *row.Rank.Status(),

			// Children are actually loaded for this node
			// only when it is not the last requested level.
			IsExpanded: row.Depth < maxDepth,

			Children: []model.BinaryTreeSlot{
				{
					Position: "left",
					Node:     nil,
				},
				{
					Position: "right",
					Node:     nil,
				},
			},
		}

		nodes[row.UserID] = node

		if row.Depth == 0 {
			rootID = row.UserID
		}
	}

	if rootID == 0 {
		return nil, fmt.Errorf(
			"binary tree response has no root",
		)
	}

	for _, row := range rows {
		if row.Depth == 0 {
			continue
		}

		if row.ParentUserID == nil ||
			row.Position == nil {
			return nil, fmt.Errorf(
				"invalid tree node: user_id=%d",
				row.UserID,
			)
		}

		parent, ok := nodes[*row.ParentUserID]
		if !ok {
			return nil, fmt.Errorf(
				"tree parent not loaded: user_id=%d parent_id=%d",
				row.UserID,
				*row.ParentUserID,
			)
		}

		child := nodes[row.UserID]

		switch *row.Position {
		case "left":
			parent.Children[0].Node = child

		case "right":
			parent.Children[1].Node = child

		default:
			return nil, fmt.Errorf(
				"invalid binary position: %q",
				*row.Position,
			)
		}
	}

	return nodes[rootID], nil
}

const maxSearchLimit = 50

func (s *service) Search(
	ctx context.Context,
	currentUserID int64,
	query string,
	limit int,
) ([]model.TreeSearchResult, error) {
	query = strings.TrimSpace(query)

	if query == "" {
		return []model.TreeSearchResult{}, nil
	}

	if limit <= 0 {
		limit = model.DefaultSearchLimit
	}

	if limit > maxSearchLimit {
		limit = maxSearchLimit
	}

	return s.tree.SearchDownline(
		ctx,
		currentUserID,
		query,
		limit,
	)
}

const (
	defaultPersonalPartnersPerPage = 20
	maxPersonalPartnersPerPage     = 100
)

type GetPersonalPartnersInput struct {
	Page    int
	PerPage int
	Query   string
}

func (s *service) GetPersonalPartners(
	ctx context.Context,
	userID int64,
	input GetPersonalPartnersInput,
) (*model.PersonalPartnersResponse, error) {
	page := input.Page
	if page <= 0 {
		page = 1
	}

	perPage := input.PerPage
	if perPage <= 0 {
		perPage = defaultPersonalPartnersPerPage
	}

	if perPage > maxPersonalPartnersPerPage {
		perPage = maxPersonalPartnersPerPage
	}

	offset := (page - 1) * perPage

	result, err := s.tree.GetPersonalPartners(
		ctx,
		model.PersonalPartnersParams{
			UserID: userID,

			Query: strings.TrimSpace(
				input.Query,
			),

			Limit:  perPage,
			Offset: offset,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get personal partners: %w",
			err,
		)
	}

	totalPages := 0

	if result.Total > 0 {
		totalPages = int(
			(result.Total + int64(perPage) - 1) /
				int64(perPage),
		)
	}

	return &model.PersonalPartnersResponse{
		Items: result.Items,

		Page:    page,
		PerPage: perPage,

		Total:      result.Total,
		TotalPages: totalPages,
	}, nil
}
