package apply_runner

import (
	"context"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/command_run"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/host_report"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner/event_writer"
	"path/filepath"
	"time"
)

func (r *Runner) hostCommandRun(
	x context.Context,
	command string,
	host string,
	source string,
) (*command_run.Run, error) {
	d, e := r.definition(command)

	if e != nil {
		return nil, e
	}

	inventoryDirectory, f := r.renderInventory(x)

	if f != nil {
		return nil, f
	}

	if inventoryDirectory != "" {
		defer system.Remove(inventoryDirectory)
	}

	directory := filepath.Join(r.cloneDirectory, r.ansibleDirectory)
	pattern, g := r.hostPattern(x, d, host, directory, inventoryDirectory)

	if g != nil {
		return nil, g
	}

	record := r.store.NewRun()
	record.Scope = command
	record.TriggerSource = source
	record.Status = provisionConstant.StoreStatusRunning
	record.GitHead = r.provision.CurrentHead(x)

	if h := r.store.Create(x, record); h != nil {
		return nil, h
	}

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
	c.Environment(constant.LoadCallbackEnvironment, constant.LoadCallback)
	c.Writers(w, nil)
	c.Start(
		x,
		adHoc(
			inventoryDirectory,
			pattern,
			constant.ModuleFlag,
			d.Module,
			constant.ArgumentFlag,
			d.Arguments,
		)...,
	)
	w.Flush()
	record.DurationMillisecond = time.Since(start).Milliseconds()
	record.Output = c.OutputString
	record.ErrorOutput = c.ErrorString
	record.Status = provisionConstant.StoreStatusSuccess

	if c.Error != nil {
		record.Status = provisionConstant.StoreStatusError
	}

	if i := r.store.Update(context.WithoutCancel(x), record); i != nil {
		return nil, i
	}

	events, j := r.events.Events(x, record.Identifier)

	if j != nil {
		return nil, j
	}

	return command_run.New(record, host_report.Results(events)), nil
}
