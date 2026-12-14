package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goitermd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goitermd/option"
	"github.com/funtimecoding/soil/pkg/tool/goitermd/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	option *option.Iterm
	daemon *daemon.Daemon
	served *model_context_server.Server
	t      *testing.T
}
