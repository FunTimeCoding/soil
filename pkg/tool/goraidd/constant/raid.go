package constant

import "time"

const (
	RaidClock    = "raid_grouping"
	RaidInterval = 5 * time.Minute

	QuietPeriod   = 2 * time.Hour
	RaidMinimum   = 5
	SquadShare    = 0.6
	RaidDayFormat = "Mon 2 Jan"

	FirstRaidDayEnvironment = "GORAID_FIRST_RAID_DAY"
)

const FreeFight = "(raid_id IS NULL OR raid_id IN (SELECT id FROM raids WHERE automatic))"
