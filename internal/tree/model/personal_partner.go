package model

import "time"

type PersonalPartner struct {
	PublicID string `json:"publicId"`

	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	RegisteredAt time.Time `json:"registeredAt"`
}

type PersonalPartnersResponse struct {
	Items []PersonalPartner `json:"items"`

	Page    int `json:"page"`
	PerPage int `json:"perPage"`

	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

type PersonalPartnersParams struct {
	UserID int64

	Query string

	Limit  int
	Offset int
}

type PersonalPartnersResult struct {
	Items []PersonalPartner
	Total int64
}
