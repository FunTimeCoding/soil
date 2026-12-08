package page

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"strings"
)

func resetText(s string) string {
	_, after, okay := strings.Cut(s, constant.UsageResetMarker)

	if !okay {
		return ""
	}

	return strings.TrimSpace(after)
}
