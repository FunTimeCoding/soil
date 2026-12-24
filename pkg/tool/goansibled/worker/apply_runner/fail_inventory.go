package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
)

func (r *Runner) failInventory(
	x context.Context,
	e error,
	triggerSource string,
	head string,
) []*run.Run {
	if classify.Reportable(e) {
		r.reporter.CaptureException(e)
	}

	record := r.store.NewRun()
	record.Scope = constant.InventoryScope
	record.TriggerSource = triggerSource
	record.Status = provisionConstant.StoreStatusError
	record.GitHead = head
	record.ErrorOutput = e.Error()

	if f := r.store.Create(x, record); f != nil && classify.Reportable(f) {
		r.reporter.CaptureException(f)
	}

	return []*run.Run{record}
}
