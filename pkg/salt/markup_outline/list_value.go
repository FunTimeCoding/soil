package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func ListValue(content string) (string, bool) {
	if content == strings.TrimSpace(constant.ListMarker) {
		return "", true
	}

	value, found := strings.CutPrefix(content, constant.ListMarker)

	return strings.TrimSpace(value), found
}
