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

func (o *Tester) Evening(
	start time.Time,
	logs bool,
) {
	o.t.Helper()

	for i := range 5 {
		name := o.SquadFight(
			start.Add(time.Duration(i)*3*time.Minute),
			"a",
			"abcdef",
		)

		if !logs {
			continue
		}

		assert.NoError(
			o.t,
			os.WriteFile(
				filepath.Join(
					o.Elite,
					join.Empty(
						strings.TrimSuffix(name, gw2Constant.ZippedLogSuffix),
						gw2Constant.DetailedWvWKillSuffix,
					),
				),
				[]byte("{}"),
				0o600,
			),
		)
	}
}
