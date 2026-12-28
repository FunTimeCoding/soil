package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (o *Tester) WriteReport(
	timestamp string,
	written time.Time,
) string {
	o.t.Helper()
	player := `{"account":"bravo","teamID":1}`
	target := `{"teamID":2,"enemyPlayer":true}`
	result := filepath.Join(
		o.Elite,
		join.Empty(timestamp, gw2Constant.DetailedWvWKillSuffix),
	)
	content := join.Empty(
		`{"timeStartStd":"2026-10-24 20:15:00 +02:00","durationMS":20000,`,
		`"fightName":"alfa","players":[`,
		strings.Repeat(join.Empty(player, ","), 4),
		player,
		`],"targets":[`,
		strings.Repeat(join.Empty(target, ","), 4),
		target,
		`]}`,
	)
	assert.NoError(o.t, os.WriteFile(result, []byte(content), 0o600))
	assert.NoError(o.t, os.Chtimes(result, written, written))

	return result
}
