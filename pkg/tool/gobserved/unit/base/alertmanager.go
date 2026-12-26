package base

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (s *Server) alertmanager(i *observability_instance.Instance) (face.AlertmanagerClient, error) {
	if s.Alert != nil && s.Alert.Has(i.Name) {
		return s.Alert.Instance(i.Name).Alertmanager, nil
	}

	return nil, not_found.Format("instance %s has no alertmanager", i.Name)
}
