package git_call

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"strings"
)

func restoresIndex(options []string) bool {
	staged := false

	for _, o := range options {
		short := !strings.HasPrefix(o, constant.LongOptionPrefix)

		if o == constant.GitWorktreeOption ||
			short && strings.ContainsRune(o, constant.GitWorktreeShort) {
			return false
		}

		if o == constant.GitStagedOption ||
			short && strings.ContainsRune(o, constant.GitStagedShort) {
			staged = true
		}
	}

	return staged
}
