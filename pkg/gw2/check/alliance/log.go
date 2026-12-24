package alliance

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/gw2"
	"github.com/funtimecoding/soil/pkg/gw2/check/alliance/exceptions"
	"github.com/funtimecoding/soil/pkg/gw2/check/alliance/option"
	"github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/join"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func Log(
	c *gw2.Client,
	o *option.Log,
) {
	path := o.Path
	tag := o.Tag
	endangeredCutoff := o.EndangeredCutoff
	currentTeam := o.Team
	start := soilTime.Parse(timeConstant.DateYear, o.LinkStartDate)
	matchupStart := time.Date(
		start.Year(),
		start.Month(),
		start.Day(),
		constant.MatchupStartHour,
		0,
		0,
		0,
		time.UTC,
	)
	console.Format(
		"Match-up start: %s\n",
		matchupStart.Format(timeConstant.DateMinute),
	)
	console.Format("Alliance tag: %s\n", tag)
	console.Format("Team: %s\n", currentTeam)
	console.Format("Endangered cutoff member: %s\n", endangeredCutoff)
	gw2.ImportAleevaFiles(o.Home, o.Temporary)
	members := gw2.GuildMembers(c, tag)
	console.Format("Members count: %d\n", len(members))
	var endangered []string

	for _, member := range members {
		endangered = append(endangered, member)

		if member == endangeredCutoff {
			break
		}
	}

	aleevaFile := gw2.LatestAleevaFile(
		system.FilesMatching(o.Temporary, constant.AleevaPrefix),
	)
	console.Format(
		"Latest Aleeva file: %s\n",
		join.Absolute(o.Temporary, aleevaFile),
	)
	var exceptionNames []string

	for _, e := range exceptions.Parse(o.Temporary) {
		exceptionNames = append(exceptionNames, e.Name)
	}

	t := table.New().Headers("Name", "Account(s)", "Team(s)").StyleFunc(
		func(
			_ int,
			_ int,
		) lipgloss.Style {
			return lipgloss.NewStyle().Padding(0, 1)
		},
	)
	s := &allianceLog{
		path:           path,
		temporary:      o.Temporary,
		currentTeam:    currentTeam,
		matchupStart:   matchupStart,
		members:        members,
		endangered:     endangered,
		aleevaFile:     aleevaFile,
		exceptionNames: exceptionNames,
		t:              t,
	}
	logAleeva(s)
	logSightings(s)
	logSeenDays(s)
	logLists(s)
}
