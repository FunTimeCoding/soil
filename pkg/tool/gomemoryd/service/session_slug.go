package service

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"strings"
)

func sessionSlug(path string) string {
	if before, _, okay := strings.CutLast(path, stringsConstant.Slash); okay {
		return before
	}

	return path
}
