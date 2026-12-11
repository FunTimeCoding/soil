package github_call

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/shell_script"
	"mvdan.cc/sh/v3/syntax"
	"strings"
)

func wordReason(w *syntax.Word) string {
	leading, readable := shell_script.LeadingCharacter(w)

	if !readable {
		return constant.GitHubUnreadableReason
	}

	argument, plain := shell_script.Argument(w)

	if leading != '-' {
		if plain && argument == constant.GitHubGraphEndpoint {
			return constant.GitHubGraphReason
		}

		return ""
	}

	if !plain {
		return constant.GitHubUnreadableReason
	}

	for _, o := range constant.GitHubWritingOptions {
		if strings.HasPrefix(argument, o) {
			return fmt.Sprintf(constant.GitHubWriteReason, argument)
		}
	}

	return ""
}
