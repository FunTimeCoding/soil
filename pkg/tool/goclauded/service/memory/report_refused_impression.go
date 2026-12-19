package memory

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"time"
)

func (s *Service) reportRefusedImpression(
	e error,
	content string,
	source string,
	captureTime time.Time,
) {
	s.reporter.CaptureDetail(
		e,
		constant.ImpressionContext,
		map[string]any{
			constant.ImpressionSource:  source,
			constant.ImpressionContent: content,
			constant.ImpressionCaptureTime: captureTime.UTC().Format(
				time.RFC3339,
			),
		},
	)
}
