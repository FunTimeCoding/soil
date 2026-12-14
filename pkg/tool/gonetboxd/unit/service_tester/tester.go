package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/netbox/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/option"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/service"
	"testing"
)

type Tester struct {
	Source      *mock_client.Client
	Reporter    *memory.Memory
	client      *mock_client.Client
	litePath    string
	powerIntent bool
	option      *option.Netbox
	service     *service.Service
	daemon      *daemon.Daemon
	t           *testing.T
}
