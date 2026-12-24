package spacing

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/types/spacing_shape"
	"strings"
)

func (s *Spacing) requireBlanks(h *spacing_shape.Shape) {
	preceded := !s.previousBlank && s.previousLine != ""

	if h.ControlStart && preceded && !h.PreviousOpensBlock {
		s.report.ChangedLine("")
		s.concern(
			constant.UnspacedControlStartKey,
			constant.UnspacedControlStartText,
			h.Number,
			h.Line,
		)
		s.pendingBraceBlank = false
	}

	if h.Exit && preceded && !h.PreviousOpensBlock {
		s.report.ChangedLine("")
		s.concern(
			constant.UnspacedExitKey,
			constant.UnspacedExitText,
			h.Number,
			h.Line,
		)
		s.pendingBraceBlank = false
	}

	if h.TopLevelDeclaration && preceded && !h.PreviousOpensBlock {
		s.report.ChangedLine("")
		s.concern(
			constant.UnspacedDeclarationKey,
			constant.UnspacedDeclarationText,
			h.Number,
			h.Line,
		)
	}

	previousVariable := strings.HasPrefix(h.PreviousTrimmed, "var ")
	previousConstant := strings.HasPrefix(h.PreviousTrimmed, "const ")
	crossKind := (previousVariable && h.Constant) || (previousConstant && h.Variable)

	if crossKind && preceded {
		s.report.ChangedLine("")
		s.concern(
			constant.UnspacedGroupsKey,
			constant.UnspacedGroupsText,
			h.Number,
			h.Line,
		)
	}

	if s.pendingBraceBlank && !h.Blank && !h.ClosingBrace {
		s.report.ChangedLine("")
		s.concern(
			constant.UnspacedControlEndKey,
			constant.UnspacedControlEndText,
			h.Number,
			h.Line,
		)
	}
}
