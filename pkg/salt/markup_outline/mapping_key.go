package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func MappingKey(content string) (string, string, bool) {
	if key, found := strings.CutSuffix(content, constant.ColonSign); found {
		return strings.TrimSpace(key), "", true
	}

	key, value, found := strings.Cut(content, ": ")

	if !found {
		return "", "", false
	}

	return strings.TrimSpace(key), strings.TrimSpace(value), true
}
