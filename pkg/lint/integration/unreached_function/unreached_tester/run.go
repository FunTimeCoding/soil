package unreached_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function/option"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function/unreached_file"
	"testing"
)

func Run(
	t *testing.T,
	callers []string,
	paths []string,
) []*unreached_file.File {
	t.Helper()
	o := option.New("testdata/src/alfa")
	o.Callers = callers
	o.Paths = paths
	result, e := unreached_function.Run(o)
	assert.NoError(t, e)

	return result
}
