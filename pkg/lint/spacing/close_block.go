package spacing

import (
	"github.com/funtimecoding/soil/pkg/lint/types/spacing_shape"
	"strings"
)

func (s *Spacing) closeBlock(h *spacing_shape.Shape) {
	if !strings.HasPrefix(
		h.Trimmed,
		"}",
	) || h.ElseContinuation || h.OpensBlock {
		s.pendingBraceBlank = false

		return
	}

	isControl := false

	if len(s.blockStack) > 0 {
		isControl = s.blockStack[len(s.blockStack)-1]
		s.blockStack = s.blockStack[:len(s.blockStack)-1]
	}

	s.pendingBraceBlank = h.Trimmed == "}" && isControl
}
