package apply_runner

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/peer"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response/local_return"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"slices"
	"strings"
	"time"
)

func (r *Runner) apply(
	x context.Context,
	parameters map[string]any,
	triggerSource string,
) any {
	head := r.provision.CurrentHead(x)
	target := constant.EveryMinion

	if v, okay := parameters[constant.Target]; okay {
		target = v.(string)
	}

	record := r.store.NewRun()
	record.Scope = target
	record.TriggerSource = triggerSource
	record.Status = provisionConstant.StoreStatusRunning
	record.GitHead = head

	if f := r.store.Create(x, record); f != nil {
		if classify.Reportable(f) {
			r.reporter.CaptureException(f)
		}

		return nil
	}

	r.logger.Structured("highstate_start", constant.Target, target)
	start := time.Now()
	result, e := peer.GuardedWrite(
		x,
		r.guard,
		func(y context.Context) (map[string]local_return.LocalReturn, error) {
			return r.salt.Highstate(y, target)
		},
	)
	record.DurationMillisecond = time.Since(start).Milliseconds()

	if e != nil {
		record.Status = provisionConstant.StoreStatusError
		record.ErrorOutput = e.Error()
		r.logger.Structured("highstate_error", "error", e.Error())
	} else {
		output, marshalError := json.MarshalIndent(result, "", "  ")
		errors.Panic(marshalError)
		record.Output = string(output)
		var silent []string

		for minion, v := range result {
			if !v.Responded {
				silent = append(silent, minion)
			}
		}

		if len(silent) > 0 {
			slices.Sort(silent)
			record.Status = provisionConstant.StoreStatusError
			record.ErrorOutput = fmt.Sprintf(
				"minion did not respond: %s",
				strings.Join(silent, ", "),
			)
			r.logger.Structured(
				"highstate_silent_minion",
				constant.Minions,
				strings.Join(silent, ", "),
			)
		} else {
			record.Status = provisionConstant.StoreStatusSuccess
			r.logger.Structured("highstate_done")
		}
	}

	if g := r.store.Update(context.WithoutCancel(x), record); g != nil &&
		classify.Reportable(g) {
		r.reporter.CaptureException(g)
	}

	return record
}
