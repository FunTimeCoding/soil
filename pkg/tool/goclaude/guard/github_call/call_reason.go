package github_call

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/shell_script"
)

func callReason(c *shell_script.Call) string {
	if c.Name != constant.GitHubCommand ||
		len(c.Words) < 2 ||
		c.Words[1].Lit() != constant.GitHubRequestCommand {
		return ""
	}

	if c.ArgumentsHidden {
		return constant.GitHubUnreadableReason
	}

	for _, w := range c.Words[2:] {
		if r := wordReason(w); r != "" {
			return r
		}
	}

	return ""
}
