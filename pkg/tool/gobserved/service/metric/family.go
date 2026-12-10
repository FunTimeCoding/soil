package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"strings"
)

func family(name string) string {
	for _, suffix := range constant.SampleSuffixes {
		if trimmed, okay := strings.CutSuffix(name, suffix); okay {
			return trimmed
		}
	}

	return name
}
