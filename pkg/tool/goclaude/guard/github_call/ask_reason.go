package github_call

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/shell_script"
	"slices"
	"strings"
)

func AskReason(
	s *shell_script.Script,
	command string,
) string {
	var reasons []string

	for _, c := range s.Calls {
		r := callReason(c)

		if r != "" && !slices.Contains(reasons, r) {
			reasons = append(reasons, r)
		}
	}

	if s.Unparsed() && constant.GitHubInvocation.MatchString(command) {
		return constant.GitHubUnreadableReason
	}

	return strings.Join(reasons, "; ")
}
