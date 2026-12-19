package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/worker/hypervisor_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

type Tester struct {
	*service_tester.Tester
	Registry *prometheus.Registry
	observer *hypervisor_observer.Observer
	t        *testing.T
}
