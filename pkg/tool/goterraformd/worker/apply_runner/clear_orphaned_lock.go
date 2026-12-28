package apply_runner

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/types/lock_detail"
	"path/filepath"
)

func (r *Runner) clearOrphanedLock(x context.Context) {
	if r.lock == nil {
		return
	}

	l, e := r.lock.Observe(x)

	if e != nil || l == nil || !l.Held() {
		return
	}

	d := lock_detail.New(l)

	if d == nil || !r.orphaned(x, d) {
		return
	}

	c := r.newRun().NoPanic()
	c.Directory = filepath.Join(r.cloneDirectory, r.terraformDirectory)
	c.Start(
		x,
		r.executable,
		constant.ForceUnlock,
		constant.ForceArgument,
		d.Identifier,
	)
	context := map[string]any{
		"lock":      d.Identifier,
		"who":       d.Who,
		"operation": d.Operation,
		"created":   d.Created,
	}

	if c.Error != nil {
		r.reporter.CaptureDetail(c.Error, constant.LockContext, context)

		return
	}

	r.metrics.LockCleared.Inc()
	r.reporter.CaptureDetail(
		fmt.Errorf("terraform state lock orphaned, force-unlocked"),
		constant.LockContext,
		context,
	)
}
