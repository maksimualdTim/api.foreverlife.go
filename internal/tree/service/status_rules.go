package service

import "api.foreverlire.pro/internal/tree/model"

type statusRule struct {
	Rank model.PartnerRank

	RequiredVolume float64

	RequiredPartners    int
	RequiredPartnerRank model.PartnerRank
}

var statusRules = []statusRule{
	{
		Rank: model.RankPartner,

		RequiredVolume: 0,

		RequiredPartners: 0,
	},

	{
		Rank: model.RankLeader,

		RequiredVolume: 1500,

		RequiredPartners: 0,
	},

	{
		Rank: model.RankBronze,

		RequiredVolume: 6000,

		RequiredPartners:    3,
		RequiredPartnerRank: model.RankPartner,
	},

	{
		Rank: model.RankSilver,

		RequiredVolume: 15000,

		RequiredPartners:    2,
		RequiredPartnerRank: model.RankLeader,
	},

	{
		Rank: model.RankGold,

		RequiredVolume: 30000,

		RequiredPartners:    2,
		RequiredPartnerRank: model.RankBronze,
	},

	{
		Rank: model.RankPlatinum,

		RequiredVolume: 60000,

		RequiredPartners:    2,
		RequiredPartnerRank: model.RankSilver,
	},

	{
		Rank: model.RankRuby,

		RequiredVolume: 120000,

		RequiredPartners:    2,
		RequiredPartnerRank: model.RankGold,
	},

	{
		Rank: model.RankEmerald,

		RequiredVolume: 240000,

		RequiredPartners:    2,
		RequiredPartnerRank: model.RankPlatinum,
	},

	{
		Rank: model.RankBrilliant,

		RequiredVolume: 600000,

		RequiredPartners:    4,
		RequiredPartnerRank: model.RankRuby,
	},

	{
		Rank: model.RankPrime,

		RequiredVolume: 1000000,

		RequiredPartners:    4,
		RequiredPartnerRank: model.RankEmerald,
	},
}
