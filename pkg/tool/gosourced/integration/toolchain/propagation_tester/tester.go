package propagation_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

type Tester struct {
	*service_tester.Tester
	t *testing.T
}
