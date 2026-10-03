package model

import "fmt"

type PartnerRank int16

const (
	RankNone      PartnerRank = -1
	RankPartner   PartnerRank = 0
	RankLeader    PartnerRank = 1
	RankBronze    PartnerRank = 2
	RankSilver    PartnerRank = 3
	RankGold      PartnerRank = 4
	RankPlatinum  PartnerRank = 5
	RankRuby      PartnerRank = 6
	RankEmerald   PartnerRank = 7
	RankBrilliant PartnerRank = 8
	RankPrime     PartnerRank = 9
)

func (r PartnerRank) Code() (string, error) {
	switch r {
	case RankPartner:
		return "partner", nil
	case RankLeader:
		return "leader", nil
	case RankBronze:
		return "bronze", nil
	case RankSilver:
		return "silver", nil
	case RankGold:
		return "gold", nil
	case RankPlatinum:
		return "platinum", nil
	case RankRuby:
		return "ruby", nil
	case RankEmerald:
		return "emerald", nil
	case RankBrilliant:
		return "brilliant", nil
	case RankPrime:
		return "prime", nil
	default:
		return "", fmt.Errorf(
			"unsupported partner rank: %d",
			r,
		)
	}
}

func (r PartnerRank) Valid() bool {
	return r >= RankNone && r <= RankPrime
}

type RequirementProgress struct {
	Current  float64 `json:"current"`
	Required float64 `json:"required"`
}

type StatusPartner struct {
	PublicID string `json:"publicId"`

	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	StatusCode string `json:"statusCode"`
}

type PartnerRequirementProgress struct {
	Current  int `json:"current"`
	Required int `json:"required"`

	Items []StatusPartner `json:"items"`
}

type StatusRequirement struct {
	Code string `json:"code"`

	Volume RequirementProgress `json:"volume"`

	Partners PartnerRequirementProgress `json:"partners"`
}

type StatusOverview struct {
	LeftVolume  float64 `json:"leftVolume"`
	RightVolume float64 `json:"rightVolume"`

	Statuses []StatusRequirement `json:"statuses"`
}

type TreeVolumes struct {
	Left  float64
	Right float64
}

type DirectPartner struct {
	PublicID string

	FirstName string
	LastName  string

	Rank PartnerRank
}

type PartnerStatus struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (r PartnerRank) Status() *PartnerStatus {
	switch r {
	case RankPartner:
		return &PartnerStatus{
			Code: "partner",
			Name: "Partner",
		}

	case RankLeader:
		return &PartnerStatus{
			Code: "leader",
			Name: "Leader",
		}

	case RankBronze:
		return &PartnerStatus{
			Code: "bronze",
			Name: "Bronze",
		}

	case RankSilver:
		return &PartnerStatus{
			Code: "silver",
			Name: "Silver",
		}

	case RankGold:
		return &PartnerStatus{
			Code: "gold",
			Name: "Gold",
		}

	case RankPlatinum:
		return &PartnerStatus{
			Code: "platinum",
			Name: "Platinum",
		}

	case RankRuby:
		return &PartnerStatus{
			Code: "ruby",
			Name: "Ruby",
		}

	case RankEmerald:
		return &PartnerStatus{
			Code: "emerald",
			Name: "Emerald",
		}

	case RankBrilliant:
		return &PartnerStatus{
			Code: "brilliant",
			Name: "Brilliant",
		}

	case RankPrime:
		return &PartnerStatus{
			Code: "prime",
			Name: "Prime",
		}

	default:
		return nil
	}
}
