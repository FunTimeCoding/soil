package target_match

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func scalarMatch(
	value any,
	pattern string,
	regex bool,
) bool {
	text := constant.NoneTitle

	if value != nil {
		text = fmt.Sprint(value)
	}

	text = strings.ToLower(text)
	pattern = strings.ToLower(pattern)

	if regex {
		return pcreMatch(pattern, text) == constant.TruthTrue
	}

	return globMatch(pattern, text)
}
