package service

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

func (s *Service) WithDelayedMerge(
	label string,
	age time.Duration,
	l *logger.Logger,
) *Service {
	s.mergeLabel = label
	s.mergeAge = age
	s.mergeLogger = l

	return s
}
