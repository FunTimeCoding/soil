package spacing

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/types/spacing_shape"
	"strings"
)

func (s *Spacing) decideTopLevelBlank(h *spacing_shape.Shape) {
	previousVariable := strings.HasPrefix(h.PreviousTrimmed, "var ")
	previousConstant := strings.HasPrefix(h.PreviousTrimmed, "const ")
	sameKind := (previousVariable && h.Variable) || (previousConstant && h.Constant)

	if sameKind {
		s.concern(
			constant.ExtraneousTopLevelBlankKey,
			constant.ExtraneousTopLevelBlankText,
			s.pendingBlankLine,
			"",
		)

		return
	}

	s.report.ChangedLine("")
}
