package service_tester

import (
	"github.com/funtimecoding/soil/pkg/backrest/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/service"
	"testing"
)

type Tester struct {
	Source   *mock_client.Client
	Reporter *memory.Memory
	Unit     []string
	units    map[string]*show.Result
	service  *service.Service
	t        *testing.T
}
