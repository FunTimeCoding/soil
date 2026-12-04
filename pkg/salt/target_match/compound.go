package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"strings"
)

func compound(
	target string,
	m *minion.Minion,
) constant.Truth {
	tokens := strings.Fields(target)

	if !compoundValidity(tokens) {
		return constant.TruthFalse
	}

	position := 0

	return compoundOr(tokens, &position, m)
}
