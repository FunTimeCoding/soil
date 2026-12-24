package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/log"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/response"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInterruptedEnrichmentLeavesFightUnenriched(t *testing.T) {
	o := service_tester.New(t)
	m := o.Mapper()
	_, e := store.New(m).SaveLogEntries(
		t.Context(),
		log.NewSlice(
			[]*response.Log{
				{FileName: "20261024-201500.zevtc", MapIdentifier: 38},
			},
		),
	)
	assert.NoError(t, e)
	player := `{"account":"bravo","teamID":1}`
	target := `{"teamID":2,"enemyPlayer":true}`
	fixture := join.Empty(
		`{"timeStartStd":"2026-10-24 20:15:00 +02:00","durationMS":20000,`,
		`"fightName":"alfa","players":[`,
		strings.Repeat(join.Empty(player, ","), 4),
		player,
		`],"targets":[`,
		strings.Repeat(join.Empty(target, ","), 4),
		target,
		`]}`,
	)
	name := join.Empty("20261024-201500", gw2Constant.DetailedWvWKillSuffix)
	assert.NoError(
		t,
		os.WriteFile(filepath.Join(o.Elite, name), []byte(fixture), 0o600),
	)
	assert.NoError(t, m.Migrator().DropTable(player_fight_statistic.Stub()))
	assert.Error(t, o.Service().EnrichFile(t.Context(), o.Elite, name))
	var row fight.Fight
	assert.NoError(t, m.First(&row).Error)
	assert.False(t, row.Enriched)
}
