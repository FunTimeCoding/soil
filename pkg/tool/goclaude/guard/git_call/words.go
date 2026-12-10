package git_call

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/shell_script"
	"strings"
)

func (c *Call) words() (
	options []string,
	positional []string,
	paths []string,
) {
	separated := false

	for _, a := range c.arguments {
		w, _ := shell_script.Argument(a)

		switch {
		case separated:
			paths = append(paths, w)
		case w == "--":
			separated = true
			paths = []string{}
		case strings.HasPrefix(w, "-"):
			options = append(options, w)
		default:
			positional = append(positional, w)
		}
	}

	return options, positional, paths
}
