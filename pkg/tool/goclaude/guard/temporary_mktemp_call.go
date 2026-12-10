package guard

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/shell_script"
	"strings"
)

func temporaryMktempCall(c *shell_script.Call) bool {
	if c.Name != constant.MktempCommand {
		return false
	}

	words := c.Words[1:]

	for i := range len(words) {
		value, _ := shell_script.Argument(words[i])

		switch {
		case value == constant.MktempPrefixOption:
			return true
		case value == constant.MktempDirectoryOption && i+1 < len(words):
			directory, _ := shell_script.Argument(words[i+1])

			return temporaryPath(directory)
		case strings.HasPrefix(value, "-"):
			continue
		default:
			return temporaryPath(value)
		}
	}

	return true
}
