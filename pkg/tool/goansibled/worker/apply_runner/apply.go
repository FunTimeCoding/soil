package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner/event_writer"
	"path/filepath"
	"time"
)

func (r *Runner) apply(
	x context.Context,
	parameters map[string]any,
	triggerSource string,
) any {
	directory := filepath.Join(r.cloneDirectory, r.ansibleDirectory)
	head := r.provision.CurrentHead(x)
	playbooks := r.playbook

	if v, okay := parameters[constant.Playbook]; okay {
		playbooks = []string{v.(string)}
	}

	hosts, limited := limit(parameters)

	if limited && len(hosts) == 0 {
		r.logger.Structured("playbook_skip", "reason", "no live host changed")

		return []*run.Run{}
	}

	inventoryDirectory, e := r.renderInventory(x)

	if e != nil {
		return r.failInventory(x, e, triggerSource, head)
	}

	if inventoryDirectory != "" {
		defer system.Remove(inventoryDirectory)
	}

	var results []*run.Run

	for _, p := range playbooks {
		record := r.store.NewRun()
		record.Scope = p
		record.TriggerSource = triggerSource
		record.Status = provisionConstant.StoreStatusRunning
		record.GitHead = head

		if f := r.store.Create(x, record); f != nil {
			if classify.Reportable(f) {
				r.reporter.CaptureException(f)
			}

			return nil
		}

		r.logger.Structured("playbook_start", constant.Playbook, p)
		start := time.Now()
		w := event_writer.New(
			context.WithoutCancel(x),
			r.events,
			r.reporter,
			record.Identifier,
		)
		c := r.newRun().NoPanic()
		c.Directory = directory
		c.Environment(constant.CallbackEnvironment, constant.EventCallback)
		c.Writers(w, nil)
		c.Start(x, command(inventoryDirectory, p, hosts)...)
		w.Flush()
		record.DurationMillisecond = time.Since(start).Milliseconds()
		record.Output = c.OutputString
		record.ErrorOutput = c.ErrorString

		if c.Error != nil {
			record.Status = provisionConstant.StoreStatusError
			r.logger.Structured(
				"playbook_error",
				constant.Playbook,
				p,
				"error",
				c.Error.Error(),
			)
		} else {
			record.Status = provisionConstant.StoreStatusSuccess
			r.logger.Structured("playbook_done", constant.Playbook, p)
		}

		if g := r.store.Update(context.WithoutCancel(x), record); g != nil &&
			classify.Reportable(g) {
			r.reporter.CaptureException(g)
		}

		results = append(results, record)
	}

	return results
}
