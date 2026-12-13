package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
)

func (s *Service) readAlertmanager(
	x context.Context,
	instance string,
	result *overview.Overview,
) error {
	v, e := s.alert.Firing(x, instance)

	if e != nil {
		return e
	}

	w, f := s.alert.Silences(x, instance, false, "")

	if f != nil {
		return f
	}

	for _, a := range v {
		result.AlertOrigin[a.Fingerprint] = instance
	}

	for _, n := range w {
		result.SilenceOrigin[n.Identifier] = instance
	}

	result.Alerts = append(result.Alerts, v...)
	result.Silences = append(result.Silences, w...)

	return nil
}
