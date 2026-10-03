package service

import (
	"context"
	"fmt"
	"math"

	"api.foreverlire.pro/internal/tree/model"
)

type StatusRepository interface {
	GetUpgradeVolumes(
		ctx context.Context,
		userID int64,
	) (model.TreeVolumes, error)

	GetDirectPartners(
		ctx context.Context,
		userID int64,
	) ([]model.DirectPartner, error)
}

type StatusService struct {
	repository StatusRepository
}

func NewStatusService(
	repository StatusRepository,
) *StatusService {
	return &StatusService{
		repository: repository,
	}
}

func (s *StatusService) GetOverview(
	ctx context.Context,
	userID int64,
) (*model.StatusOverview, error) {
	volumes, err := s.repository.GetUpgradeVolumes(
		ctx,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get status volumes: %w",
			err,
		)
	}

	partners, err :=
		s.repository.GetDirectPartners(
			ctx,
			userID,
		)

	if err != nil {
		return nil, fmt.Errorf(
			"get direct partners: %w",
			err,
		)
	}

	matchedVolume := math.Min(
		volumes.Left,
		volumes.Right,
	)

	statuses := make(
		[]model.StatusRequirement,
		0,
		len(statusRules),
	)

	for _, rule := range statusRules {
		code, err := rule.Rank.Code()
		if err != nil {
			return nil, err
		}

		requirement := model.StatusRequirement{
			Code: code,

			Volume: model.RequirementProgress{
				Current:  matchedVolume,
				Required: rule.RequiredVolume,
			},

			Partners: model.PartnerRequirementProgress{
				Required: rule.RequiredPartners,

				Items: []model.StatusPartner{},
			},
		}

		// Partner and Leader have no
		// personal-partner requirement.
		if rule.RequiredPartners > 0 {
			for _, partner := range partners {
				if partner.Rank <
					rule.RequiredPartnerRank {
					continue
				}

				partnerCode, err :=
					partner.Rank.Code()
				if err != nil {
					return nil, err
				}

				requirement.Partners.Items =
					append(
						requirement.Partners.Items,
						model.StatusPartner{
							PublicID: partner.PublicID,

							FirstName: partner.FirstName,

							LastName: partner.LastName,

							StatusCode: partnerCode,
						},
					)
			}

			requirement.Partners.Current =
				len(
					requirement.Partners.Items,
				)
		}

		statuses = append(
			statuses,
			requirement,
		)
	}

	return &model.StatusOverview{
		LeftVolume:  volumes.Left,
		RightVolume: volumes.Right,

		Statuses: statuses,
	}, nil
}
