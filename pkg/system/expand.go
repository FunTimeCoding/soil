package system

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"strings"
)

func Expand(
	home string,
	path string,
) string {
	if after, okay := strings.CutPrefix(path, constant.Tilde); okay {
		return HomePath(home, after)
	}

	return path
}
