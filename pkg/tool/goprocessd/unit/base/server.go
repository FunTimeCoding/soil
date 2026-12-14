package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
	"testing"
)

type Server struct {
	Reporter *memory.Memory
	procfile string
	option   *option.Option
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
