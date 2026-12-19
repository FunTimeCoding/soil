package clock_tester

import (
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/service_tester"
	"testing"
)

type Tester struct {
	*service_tester.Tester
	clock *operation_clock.Clock
	t     *testing.T
}
