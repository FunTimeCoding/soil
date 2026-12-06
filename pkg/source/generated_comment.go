package source

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"strings"
)

func generatedComment(text string) bool {
	for line := range strings.SplitSeq(text, stringsConstant.Unix) {
		rest, okay := strings.CutPrefix(line, constant.GeneratedMarker)

		if okay && strings.HasSuffix(rest, constant.GeneratedSuffix) {
			return true
		}
	}

	return false
}
