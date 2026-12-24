package transcript

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"strings"
)

func recorded(name string) bool {
	for _, prefix := range constant.RecordedTools {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}
