package file_identity

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"strings"
)

func trimPlatformSuffix(stem string) string {
	for _, suffix := range constant.PlatformSuffixes {
		if before, okay := strings.CutSuffix(stem, suffix); okay {
			return before
		}
	}

	return stem
}
