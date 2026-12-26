package base

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (s *Server) loki(i *observability_instance.Instance) (face.LokiClient, error) {
	if s.Log != nil && s.Log.Has(i.Name) {
		return s.Log.Instance(i.Name), nil
	}

	if s.Alert != nil && s.Alert.Has(i.Name) {
		return s.Alert.Instance(i.Name).Loki, nil
	}

	return nil, not_found.Format("instance %s has no loki", i.Name)
}
