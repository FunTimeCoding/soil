package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/sublime/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/option"
	"testing"
)

type Server struct {
	Source   *mock_client.Client
	Reporter *memory.Memory
	option   *option.Sublime
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
