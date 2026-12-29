package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	argocdMock "github.com/funtimecoding/soil/pkg/kubernetes/argocd/mock_client"
	usageMock "github.com/funtimecoding/soil/pkg/nextcloud/usage/mock_client"
	prometheusMock "github.com/funtimecoding/soil/pkg/prometheus/mock_client"
	concernMock "github.com/funtimecoding/soil/pkg/service_concern/concern_client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/concern_overview"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/link_board"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
	"testing"
)

type Tester struct {
	Prometheus *prometheusMock.Client
	Argocd     *argocdMock.Client
	Usage      *usageMock.Client
	Concern    *concernMock.Client
	Reporter   *memory.Memory
	overview   *concern_overview.Service
	board      *board_definition.Definition
	litePath   string
	service    *link_board.Service
	daemon     *daemon.Daemon
	t          *testing.T
}
