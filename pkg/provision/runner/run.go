package runner

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/update"
	"time"
)

func (r *Runner) run(y context.Context) {
	defer close(r.finished)
	defer r.drainChannels()

	if r.setupFunction != nil && !r.setupFunction(y) {
		return
	}

	r.recovery.RunContext(y, func() { r.gitClone(y) })
	r.recovery.RunContext(y, func() { r.loadPause(y) })
	r.initialize(y)
	r.recovery.RunContext(y, func() { r.timed(y) })
	syncTicker := time.NewTicker(constant.RunnerSyncInterval)
	defer syncTicker.Stop()
	applyTicker := time.NewTicker(constant.RunnerApplyInterval)
	defer applyTicker.Stop()
	cleanupTicker := time.NewTicker(24 * time.Hour)
	defer cleanupTicker.Stop()

	for !r.stopped() {
		select {
		case <-r.stop:
			return
		case <-y.Done():
			return
		case <-syncTicker.C:
			r.recovery.RunContext(y, func() { r.expirePause(y) })

			if r.syncTick(y) {
				r.initialize(y)
				r.recovery.RunContext(y, func() { r.timed(y) })
				applyTicker.Reset(constant.RunnerApplyInterval)
			}
		case <-applyTicker.C:
			r.initialize(y)
			r.recovery.RunContext(y, func() { r.timed(y) })
		case <-r.resumed:
			r.initialize(y)
			r.recovery.RunContext(y, func() { r.timed(y) })
			applyTicker.Reset(constant.RunnerApplyInterval)
		case request := <-r.sync:
			var result *update.Result
			r.recovery.RunContext(y, func() { result = r.pull(y) })

			if result == nil {
				result = update.NewResult()
				result.Error = fmt.Errorf("sync failed")
				r.syncFailures++
				r.recovery.RunContext(y, func() { r.healRepository(y) })
			} else {
				r.syncFailures = 0
			}

			request.Response <- result
		case request := <-r.trigger:
			r.triggered(y, request)
		case <-cleanupTicker.C:
			r.recovery.Run(r.pruneQuarantine)

			if r.cleanupFunction != nil {
				r.recovery.RunContext(
					y,
					func() { r.capture(r.cleanupFunction(y)) },
				)
			}
		}
	}
}
