package convert

import (
	"github.com/funtimecoding/soil/pkg/raid/elite"
	"github.com/funtimecoding/soil/pkg/raid/elite_parser"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
)

func Statistics(f *elite.Fight) []*player_fight_statistic.Statistic {
	if !elite_parser.IsValidFight(f) {
		return nil
	}

	var result []*player_fight_statistic.Statistic

	for _, stat := range elite_parser.Extract(f) {
		row := player_fight_statistic.Stub()
		row.Account = stat.Identity.Account
		row.Name = stat.Identity.Name
		row.Profession = stat.Identity.Profession
		row.GroupNumber = stat.Identity.Group
		row.Commander = stat.Identity.Commander
		row.ActiveTimeMS = stat.Identity.ActiveTimeMS
		row.Damage = stat.Offensive.Damage
		row.DamageTaken = stat.Defensive.DamageTaken
		row.DownstateCount = stat.Defensive.DownstateCount
		row.DeadCount = stat.Defensive.DeadCount
		row.Kills = stat.Offensive.Kills
		row.Downs = stat.Offensive.Downs
		row.BoonStrips = stat.Support.BoonStrips
		row.ConditionCleanses = stat.Support.ConditionCleanses
		row.Healing = stat.Support.Healing
		row.Barrier = stat.Support.Barrier
		row.DodgeCount = stat.Defensive.DodgeCount
		row.EvadedCount = stat.Defensive.EvadedCount
		row.BlockedCount = stat.Defensive.BlockedCount
		row.InvulnedCount = stat.Defensive.InvulnedCount
		row.StabilityUptime = stat.Boons.Stability
		row.MightUptime = stat.Boons.Might
		row.FuryUptime = stat.Boons.Fury
		row.QuicknessUptime = stat.Boons.Quickness
		row.ProtectionUptime = stat.Boons.Protection
		row.ResistanceUptime = stat.Boons.Resistance
		row.CommanderDistance = stat.Identity.CommanderDistance
		result = append(result, row)
	}

	return result
}
