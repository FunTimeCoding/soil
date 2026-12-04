package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"regexp"
	"strings"
)

func referenceOf(path string) (string, *regexp.Regexp) {
	path = strings.TrimSuffix(path, "/")

	if strings.Contains(path, constant.VariableBegin) {
		return "", dynamicPattern(
			join.Empty(path, constant.VariableBegin, constant.VariableEnd),
		)
	}

	return path, nil
}
