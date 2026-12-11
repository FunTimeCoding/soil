package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
)

func (o *Tester) Directory() *directory.Directory {
	o.t.Helper()
	o.SeedDirectory()
	result, e := o.Service().Directory(o.t.Context(), "alfa")
	assert.FatalOnError(o.t, e)
	assert.Count(o.t, 3, result.Targets)

	return result
}
