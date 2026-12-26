package option

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func BuildLoki(i *observability_instance.Instance) (face.LokiClient, error) {
	c := i.Loki

	if c == nil {
		return nil, not_found.Format("instance %s has no loki", i.Name)
	}

	return loki.New(c.Host, c.Port, c.Secure, c.User, c.Password, false), nil
}
