package claude_launch

import (
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"strings"
)

func resumption(arguments []string) (string, bool) {
	resumed := ""

	for i, a := range arguments {
		switch {
		case a == constant.ResumeShortFlag || a == constant.ResumeLongFlag:
			if i+1 == len(arguments) ||
				strings.HasPrefix(arguments[i+1], "-") {
				return "", false
			}

			resumed = arguments[i+1]
		case strings.HasPrefix(a, key_value.Equals(constant.ResumeLongFlag, "")):
			resumed = strings.TrimPrefix(
				a,
				key_value.Equals(constant.ResumeLongFlag, ""),
			)
		case a == constant.ContinueShortFlag || a == constant.ContinueLongFlag:
			return "", false
		}
	}

	return resumed, true
}
