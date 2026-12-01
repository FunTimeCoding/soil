package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/event_store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
)

func (o *Tester) StoredTasks(run uint) []*task_result.Result {
	o.t.Helper()
	d := lite.New(logger.New(o.t.Context()), o.litePath)
	defer relational.CloseMapper(d)
	result, e := event_store.New(d).Tasks(run)

	if e != nil {
		o.t.Fatal(e)
	}

	return result
}
