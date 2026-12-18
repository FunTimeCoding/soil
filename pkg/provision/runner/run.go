package runner

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/update"
	"time"
)

func (r *Runner) run() {
	defer close(r.finished)
	defer r.drainChannels()

	if r.setupFunction != nil && !r.setupFunction(r.context) {
		return
	}

	r.recovery.Run(r.gitClone)
	r.recovery.Run(r.loadPause)

	if r.initFunction != nil {
		r.recovery.Run(r.initFunction)
	}

	r.recovery.Run(
		func() {
			r.timed()
		},
	)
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
		case <-syncTicker.C:
			r.recovery.Run(r.expirePause)

			if r.syncTick() {
				if r.initFunction != nil {
					r.recovery.Run(r.initFunction)
				}

				r.recovery.Run(
					func() {
						r.timed()
					},
				)
				applyTicker.Reset(constant.RunnerApplyInterval)
			}
		case <-applyTicker.C:
			if r.initFunction != nil {
				r.recovery.Run(r.initFunction)
			}

			r.recovery.Run(func() { r.timed() })
		case <-r.resumed:
			if r.initFunction != nil {
				r.recovery.Run(r.initFunction)
			}

			r.recovery.Run(func() { r.timed() })
			applyTicker.Reset(constant.RunnerApplyInterval)
		case request := <-r.sync:
			var result *update.Result
			r.recovery.Run(func() { result = r.pull() })

			if result == nil {
				result = update.NewResult()
				result.Error = fmt.Errorf("sync failed")
				r.syncFailures++
				r.recovery.Run(r.healRepository)
			} else {
				r.syncFailures = 0
			}

			request.Response <- result
		case request := <-r.trigger:
			r.triggered(request)
		case <-cleanupTicker.C:
			r.recovery.Run(r.pruneQuarantine)

			if r.cleanupFunction != nil {
				r.recovery.Run(r.cleanupFunction)
			}
		}
	}
}
