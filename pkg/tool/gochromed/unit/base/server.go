package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/option"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	option *option.Chrome
	daemon *daemon.Daemon
	served *model_context_server.Server
	t      *testing.T
}
