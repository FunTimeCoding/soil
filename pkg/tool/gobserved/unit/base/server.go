package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/log_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	Metric         *metric_tester.Tester
	Alert          *alert_tester.Tester
	Log            *log_tester.Tester
	option         *option.Observe
	daemon         *daemon.Daemon
	withoutGrafana bool
	served         *model_context_server.Server
	t              *testing.T
}
