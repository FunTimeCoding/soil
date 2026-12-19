package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/option"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/service"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

type Tester struct {
	t        *testing.T
	Option   *option.Ansible
	Reporter *memory.Memory
	Registry *prometheus.Registry
	service  *service.Service
	runner   *apply_runner.Runner
	capture  string
	litePath string
}
