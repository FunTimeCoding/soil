package store

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"path/filepath"
	"strings"
)

func isHidden(path string) bool {
	for segment := range strings.SplitSeq(path, string(filepath.Separator)) {
		if strings.HasPrefix(segment, stringsConstant.Dot) {
			return true
		}
	}

	return false
}
