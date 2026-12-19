package service_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goagentd/service"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/worker/agent_runner"
	"testing"
)

type Tester struct {
	Runner  *agent_runner.Runner
	service *service.Service
	t       *testing.T
}
