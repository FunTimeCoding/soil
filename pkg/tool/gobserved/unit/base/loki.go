package base

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func (s *Server) loki(i *instance.Instance) (face.LokiClient, error) {
	if s.Log != nil && s.Log.Has(i.Name) {
		return s.Log.Instance(i.Name), nil
	}

	return nil, not_found.Format("instance %s has no loki", i.Name)
}
