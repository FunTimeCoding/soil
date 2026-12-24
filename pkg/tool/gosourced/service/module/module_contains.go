package module

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func moduleContains(
	modulePath string,
	packagePath string,
) bool {
	return packagePath == modulePath ||
		strings.HasPrefix(packagePath, join.Empty(modulePath, "/"))
}
