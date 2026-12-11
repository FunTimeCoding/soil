package gobserve

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	sentryFace "github.com/funtimecoding/soil/pkg/errors/sentry/face"
	kubernetesFace "github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
	observeFace "github.com/funtimecoding/soil/pkg/tool/gobserved/face"
)

type Clients struct {
	Alertmanager func() face.AlertmanagerClient
	Prometheus   func() face.PrometheusClient
	Loki         func() *loki.Client
	Sentry       func() sentryFace.SentryClient
	Kubernetes   func() kubernetesFace.KubernetesClient
	Opsgenie     func() *opsgenie.Client
	Observe      func() observeFace.Client
}
