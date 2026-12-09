package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/grafana/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/service"
	"testing"
)

type Tester struct {
	t        *testing.T
	Client   *mock_client.Client
	Reporter *memory.Memory
	service  *service.Service
}
