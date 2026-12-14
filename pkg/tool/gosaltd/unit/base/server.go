package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/option"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	option *option.Salt
	daemon *daemon.Daemon
	served *model_context_server.Server
	t      *testing.T
}
