package module_tester

import (
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"testing"
)

type Tester struct {
	t         *testing.T
	Directory string
	Root      string
	Clock     *clock_tester.Clock
}
