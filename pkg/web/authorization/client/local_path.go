package client

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"strings"
)

func localPath(raw string) string {
	if !strings.HasPrefix(raw, stringsConstant.Slash) ||
		strings.HasPrefix(raw, stringsConstant.DoubleSlash) ||
		strings.HasPrefix(raw, "/\\") {
		return constant.RootPath
	}

	return raw
}
