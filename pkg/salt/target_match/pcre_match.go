package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"regexp"
)

func pcreMatch(
	pattern string,
	value string,
) constant.Truth {
	if look, rest, found := leadingLookahead(pattern); found {
		ahead := pcreMatch(look, value)
		after := pcreMatch(rest, value)

		switch {
		case ahead == constant.TruthUnknown || after == constant.TruthUnknown:
			return constant.TruthUnknown
		case ahead == constant.TruthTrue:
			return constant.TruthFalse
		}

		return after
	}

	expression, e := regexp.Compile(
		join.Empty("^(?:", pattern, constant.ParenClose),
	)

	if e != nil {
		return constant.TruthUnknown
	}

	return booleanTruth(expression.MatchString(value))
}
