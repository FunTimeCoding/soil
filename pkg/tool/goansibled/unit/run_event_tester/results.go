package run_event_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/projection"
)

func (o *Tester) Results() []*task_result.Result {
	o.t.Helper()
	p := projection.New()
	var result []*task_result.Result

	for _, e := range o.Events() {
		result = append(result, p.Add(e)...)
	}

	return result
}
