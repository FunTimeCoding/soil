package system

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"strings"
)

func Expand(
	home string,
	path string,
) string {
	if strings.HasPrefix(path, constant.Tilde) {
		return HomePath(home, strings.TrimPrefix(path, constant.Tilde))
	}

	return path
}
