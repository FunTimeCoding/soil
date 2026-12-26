package goreplace_tester

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/constant"
)

func FileLine(path string) string {
	return join.Empty(constant.FileMarker, path, "\n")
}
