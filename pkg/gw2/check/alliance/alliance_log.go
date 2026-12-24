package alliance

import (
	"charm.land/lipgloss/v2/table"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/log"
	"time"
)

type allianceLog struct {
	path                string
	temporary           string
	currentTeam         string
	matchupStart        time.Time
	members             []string
	endangered          []string
	aleevaFile          string
	exceptionNames      []string
	t                   *table.Table
	teamMembers         []string
	discordMembers      []string
	confirmedNonMembers []string
	verifiedAccounts    []string
	rowCount            int
	logs                []*log.Log
	guildReport         map[string][]string
	seenDays            []*log.SeenDaysMember
	neverSeenDays       []string
}
