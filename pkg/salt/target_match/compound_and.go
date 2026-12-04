package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
)

func compoundAnd(
	tokens []string,
	position *int,
	m *minion.Minion,
) constant.Truth {
	result := compoundNot(tokens, position, m)

	for *position < len(tokens) &&
		(tokens[*position] == constant.CompoundAnd ||
			tokens[*position] == constant.CompoundNot) {
		if tokens[*position] == constant.CompoundAnd {
			*position++
		}

		right := compoundNot(tokens, position, m)

		switch {
		case result == constant.TruthFalse || right == constant.TruthFalse:
			result = constant.TruthFalse
		case result == constant.TruthUnknown || right == constant.TruthUnknown:
			result = constant.TruthUnknown
		default:
			result = constant.TruthTrue
		}
	}

	return result
}
