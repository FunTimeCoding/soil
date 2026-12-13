package gobserve

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	sentryFace "github.com/funtimecoding/soil/pkg/errors/sentry/face"
	kubernetesFace "github.com/funtimecoding/soil/pkg/kubernetes/face"
	observeFace "github.com/funtimecoding/soil/pkg/tool/gobserved/face"
)

type Clients struct {
	Sentry     func() sentryFace.SentryClient
	Kubernetes func() kubernetesFace.KubernetesClient
	Opsgenie   func() *opsgenie.Client
	Observe    func() observeFace.Client
}
