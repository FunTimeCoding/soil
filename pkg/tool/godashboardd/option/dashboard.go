package option

import (
	kubernetes "github.com/funtimecoding/soil/pkg/kubernetes/face"
	nextcloud "github.com/funtimecoding/soil/pkg/nextcloud/face"
	metric "github.com/funtimecoding/soil/pkg/prometheus/face"
	concern "github.com/funtimecoding/soil/pkg/service_concern/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Dashboard struct {
	option.Web
	Metric          option.Web
	Board           *board_definition.Definition
	PostgresLocator string
	LitePath        string
	Prometheus      func() metric.PrometheusClient
	Argocd          func() kubernetes.ArgocdClient
	Usage           func() nextcloud.UsageClient
	Concern         func() concern.ConcernClient
}
