package spacing

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/types/spacing_shape"
	"strings"
)

func (s *Spacing) decideHeldBlank(h *spacing_shape.Shape) bool {
	if strings.HasPrefix(h.Trimmed, constant.CommentPrefix) {
		s.report.ChangedLine("")
		s.report.ChangedLine(h.Line)
		s.pendingBlank = false
		s.pendingBraceBlank = false

		return true
	}

	s.pendingBlank = false

	if h.TopLevel {
		s.decideTopLevelBlank(h)

		return false
	}

	if h.PreviousOpensBlock {
		s.concern(
			constant.PaddedBlockKey,
			constant.PaddedBlockText,
			s.pendingBlankLine,
			"",
		)
	} else if s.pendingBraceBlank {
		s.report.ChangedLine("")
		s.pendingBraceBlank = false
	} else if h.ControlStart || h.Exit || h.Deferral {
		s.report.ChangedLine("")
	} else {
		s.concern(
			constant.PaddedBlockKey,
			constant.PaddedBlockText,
			s.pendingBlankLine,
			"",
		)
	}

	return false
}
