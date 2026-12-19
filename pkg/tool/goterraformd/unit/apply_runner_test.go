package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/apply_runner"
	"reflect"
	"testing"
)

func TestRunnerImplementsDrainer(t *testing.T) {
	assert.True(
		t,
		reflect.TypeFor[*apply_runner.Runner]().Implements(
			reflect.TypeFor[face.Drainer](),
		),
	)
}
