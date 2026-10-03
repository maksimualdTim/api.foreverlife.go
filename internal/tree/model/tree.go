package model

import "time"

type PartnerStatus struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type BinaryTreeSlot struct {
	Position string           `json:"position"`
	Node     *PartnerTreeNode `json:"node"`
}

type PartnerTreeNode struct {
	PublicID string `json:"publicId"`

	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	SponsorPublicID *string `json:"sponsorPublicId"`

	LeftBranchPublicID  *string `json:"leftBranchPublicId"`
	RightBranchPublicID *string `json:"rightBranchPublicId"`

	LeftVolume  float64 `json:"leftVolume"`
	RightVolume float64 `json:"rightVolume"`

	PackageName *string `json:"packageName"`

	RegisteredAt *time.Time `json:"registeredAt"`

	Status PartnerStatus `json:"status"`

	IsExpanded bool `json:"isExpanded"`

	Children []BinaryTreeSlot `json:"children"`
}

type TreeRow struct {
	UserID int64

	ParentUserID *int64
	Position     *string
	Depth        int

	PublicID string

	FirstName string
	LastName  string

	SponsorPublicID *string

	LeftBranchPublicID  *string
	RightBranchPublicID *string

	LeftVolume  float64
	RightVolume float64

	RegisteredAt time.Time
}

type TreeSearchResult struct {
	PublicID  string `json:"publicId"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

const (
	DefaultTreeDepth   = 3
	DefaultSearchLimit = 20
)
