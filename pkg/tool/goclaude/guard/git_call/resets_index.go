package git_call

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"slices"
)

func resetsIndex(
	options []string,
	positional []string,
	paths []string,
) bool {
	for _, o := range options {
		if !slices.Contains(constant.GitQuietOptions, o) {
			return false
		}
	}

	if paths == nil {
		return len(positional) == 0
	}

	return len(paths) > 0 && len(positional) <= 1
}
