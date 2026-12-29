package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"time"
)

func (o *Tester) SquadFight(
	start time.Time,
	leader string,
	people string,
) string {
	o.t.Helper()
	m := o.Mapper()
	f := fight.Stub()
	f.Filename = join.Empty(start.Format("20060102-150405"), ".zevtc")
	f.Timestamp = start
	f.DurationMS = 60000
	f.Enriched = true
	assert.NoError(o.t, m.Create(f).Error)

	for _, p := range people {
		s := player_fight_statistic.Stub()
		s.Filename = f.Filename
		s.Account = string(p)
		s.Name = string(p)
		s.Commander = string(p) == leader
		assert.NoError(o.t, m.Create(s).Error)
	}

	return f.Filename
}
