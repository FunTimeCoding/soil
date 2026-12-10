package claude_launch

import (
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"strings"
)

func without(
	environment []string,
	key string,
) []string {
	var result []string

	for _, v := range environment {
		if !strings.HasPrefix(v, key_value.Equals(key, "")) {
			result = append(result, v)
		}
	}

	return result
}
