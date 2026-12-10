package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
)

func (w *Walk) subcommandWords(
	words []string,
	arguments []*syntax.Word,
) []string {
	skip := 0

	switch words[0] {
	case constant.KubectlCommand:
		skip = kubectlLeading(words)
	case constant.GitCommand:
		skip = w.gitLeading(words, arguments)
	}

	if skip == 0 {
		return words
	}

	return append([]string{words[0]}, words[1+skip:]...)
}
