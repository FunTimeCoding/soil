package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/option"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/peer_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

type Server struct {
	*peer_tester.Peers
	t             *testing.T
	daemon        *daemon.Daemon
	registry      *prometheus.Registry
	option        *option.Option
	Store         *store_tester.Tester
	ContextServer *model_context_server.Server
}
