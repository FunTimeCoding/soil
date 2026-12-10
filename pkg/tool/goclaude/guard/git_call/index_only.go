package git_call

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"slices"
)

func (c *Call) indexOnly() bool {
	options, positional, paths := c.words()

	switch c.subcommand {
	case constant.GitRemoveSubcommand:
		return slices.Contains(options, constant.GitCachedOption)
	case constant.GitRestoreSubcommand:
		return restoresIndex(options)
	case constant.GitResetSubcommand:
		return resetsIndex(options, positional, paths)
	default:
		return false
	}
}
