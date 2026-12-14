package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/option"
	"testing"
)

type Server struct {
	Source   *mock_client.Client
	Reporter *memory.Memory
	option   *option.Server
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
