package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	kubernetes "github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/option"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/service"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/client/mock_client"
	opnsense "github.com/funtimecoding/soil/pkg/tool/gopnsensed/client/mock_client"
	process "github.com/funtimecoding/soil/pkg/tool/goprocessd/client/mock_client"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

type Tester struct {
	Option     *option.Atlas
	Service    *service.Service
	Store      *store.Store
	Registry   *prometheus.Registry
	Netbox     *netbox.Client
	Kubernetes *kubernetes.Client
	Lease      *opnsense.Client
	Process    *process.Client
	Reporter   *memory.Memory
	test       *testing.T
}
