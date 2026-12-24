package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func qualifier(
	packagePath string,
	module string,
) string {
	return join.Empty(
		strings.TrimPrefix(strings.TrimPrefix(packagePath, module), "/"),
		constant.NameSeparator,
	)
}
