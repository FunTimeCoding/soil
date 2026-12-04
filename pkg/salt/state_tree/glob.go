package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"regexp"
	"strings"
)

func glob(pattern string) *regexp.Regexp {
	quoted := regexp.QuoteMeta(pattern)
	quoted = strings.ReplaceAll(quoted, `\*`, constant.AnyExpression)
	quoted = strings.ReplaceAll(quoted, `\?`, constant.AnyCharacterExpression)

	return regexp.MustCompile(join.Empty("^", quoted, "$"))
}
