package reshape

import (
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/constant"
	"strings"
)

func kept(path string) bool {
	for _, r := range constant.Resources {
		if strings.HasPrefix(path, r) {
			return true
		}
	}

	return false
}
