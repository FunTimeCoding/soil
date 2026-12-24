package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
)

func (o *Tester) StoredLines(run uint) []*event_line.Line {
	o.t.Helper()
	d := lite.New(logger.New(o.t.Context()), o.litePath)
	defer relational.CloseMapper(d)
	result, e := store.New(d).Lines(o.t.Context(), run)

	if e != nil {
		o.t.Fatal(e)
	}

	return result
}
