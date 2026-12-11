package service_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/chromium/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/service"
	"testing"
)

type Tester struct {
	Chromium *mock_client.Client
	Reporter *memory.Memory
	service  *service.Service
	t        *testing.T
}
