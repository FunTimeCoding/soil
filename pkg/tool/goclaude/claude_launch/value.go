package claude_launch

import (
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"strings"
)

func value(
	environment []string,
	key string,
) string {
	for _, v := range environment {
		if found, okay := strings.CutPrefix(v, key_value.Equals(key, "")); okay {
			return found
		}
	}

	return ""
}
