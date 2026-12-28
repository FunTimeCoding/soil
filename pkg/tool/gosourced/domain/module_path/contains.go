package module_path

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func Contains(
	module string,
	path string,
) bool {
	return path == module || strings.HasPrefix(path, join.Empty(module, "/"))
}
