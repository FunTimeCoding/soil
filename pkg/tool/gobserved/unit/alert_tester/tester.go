package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"testing"
)

type Tester struct {
	Reporter  *memory.Memory
	instances map[string]*Clients
	service   *alert.Service
	t         *testing.T
}
