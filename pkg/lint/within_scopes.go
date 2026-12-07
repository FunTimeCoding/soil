package lint

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func WithinScopes(
	path string,
	scopes []string,
) bool {
	for _, s := range scopes {
		if path == s ||
			strings.HasPrefix(path, join.Empty(s, stringsConstant.Slash)) {
			return true
		}
	}

	return false
}
