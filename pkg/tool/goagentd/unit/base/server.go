package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/option"
	"testing"
)

type Server struct {
	option *option.Agent
	daemon *daemon.Daemon
	served *model_context_server.Server
	t      *testing.T
}
