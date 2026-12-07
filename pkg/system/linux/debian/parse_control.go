package debian

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"strings"
)

func parseControl(text string) *Control {
	result := &Control{}

	for _, line := range strings.Split(text, "\n") {
		key, value, found := strings.Cut(line, ":")

		if !found {
			continue
		}

		switch key {
		case constant.DebianPackageField:
			result.Package = strings.TrimSpace(value)
		case constant.DebianVersionField:
			result.Version = strings.TrimSpace(value)
		}
	}

	if result.Package == "" || result.Version == "" {
		panic("control file names no package or no version")
	}

	return result
}
