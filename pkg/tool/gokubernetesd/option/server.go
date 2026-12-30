package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Server struct {
	option.Web
	Metric          option.Web
	Arm             bool
	PostgresLocator string
	LitePath        string
	ArgocdLocator   string
	Clock           func() time.Time
	Clusters        func() map[string]*cluster_client.Client
}
