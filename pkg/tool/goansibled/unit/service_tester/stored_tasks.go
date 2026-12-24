package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
)

func (o *Tester) StoredTasks(run uint) []*task_result.Result {
	o.t.Helper()
	d := lite.New(logger.New(o.t.Context()), o.litePath)
	defer relational.CloseMapper(d)
	result, e := store.New(d).Tasks(o.t.Context(), run)

	if e != nil {
		o.t.Fatal(e)
	}

	return result
}
