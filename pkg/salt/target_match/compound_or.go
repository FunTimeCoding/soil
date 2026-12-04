package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
)

func compoundOr(
	tokens []string,
	position *int,
	m *minion.Minion,
) constant.Truth {
	result := compoundAnd(tokens, position, m)

	for *position < len(tokens) && tokens[*position] == constant.CompoundOr {
		*position++
		right := compoundAnd(tokens, position, m)

		switch {
		case result == constant.TruthTrue || right == constant.TruthTrue:
			result = constant.TruthTrue
		case result == constant.TruthUnknown || right == constant.TruthUnknown:
			result = constant.TruthUnknown
		default:
			result = constant.TruthFalse
		}
	}

	return result
}
