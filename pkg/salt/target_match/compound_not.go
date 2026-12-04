package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
)

func compoundNot(
	tokens []string,
	position *int,
	m *minion.Minion,
) constant.Truth {
	token := tokens[*position]
	*position++

	switch token {
	case constant.CompoundNot:
		switch compoundNot(tokens, position, m) {
		case constant.TruthTrue:
			return constant.TruthFalse
		case constant.TruthFalse:
			return constant.TruthTrue
		}

		return constant.TruthUnknown
	case constant.CompoundOpen:
		result := compoundOr(tokens, position, m)
		*position++

		return result
	}

	return compoundOperand(token, m)
}
