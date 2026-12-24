package runner_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"time"
)

func (o *Tester) AwaitHeld(count int) []run.Run {
	o.t.Helper()
	deadline := time.Now().Add(5 * time.Second)

	for {
		recent, e := o.Runs.Recent(o.t.Context(), count+10, "")
		assert.NoError(o.t, e)
		var result []run.Run

		for _, r := range recent {
			if r.Status == constant.StoreStatusPaused {
				result = append(result, r)
			}
		}

		if len(result) >= count {
			return result
		}

		if time.Now().After(deadline) {
			o.t.Fatalf(
				"timed out waiting for %d held runs, got %d",
				count,
				len(result),
			)
		}

		time.Sleep(10 * time.Millisecond)
	}
}
