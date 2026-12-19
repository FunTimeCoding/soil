package service

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (s *Service) quietReconcile(
	hypervisor string,
	e error,
) bool {
	if connection.Classify(e) != nil || unavailable.Is(e) ||
		!classify.Reportable(e) {
		s.logger.Plain("reconcile %s: %v", hypervisor, e)

		return true
	}

	return false
}
