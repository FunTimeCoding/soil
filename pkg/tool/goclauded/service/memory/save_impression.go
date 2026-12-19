package memory

import (
	"context"
	"time"
)

func (s *Service) saveImpression(
	x context.Context,
	content string,
	source string,
	captureTime time.Time,
) error {
	return s.memoryGuard.Write(
		x,
		func(y context.Context) error {
			return s.memory.PostImpressions(y, content, source, captureTime)
		},
	)
}
