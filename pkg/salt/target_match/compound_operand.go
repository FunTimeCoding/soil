package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
)

func compoundOperand(
	token string,
	m *minion.Minion,
) constant.Truth {
	letter, delimiter, pattern, found := compoundEngine(token)

	if !found {
		return booleanTruth(globMatch(token, m.Identifier))
	}

	kind, known := constant.CompoundMatchers[letter]

	switch {
	case !known:
		return constant.TruthUnknown
	case kind == constant.MatchGrain:
		return grainMatch(pattern, m, false, delimiter)
	case kind == constant.MatchGrainPcre:
		return grainMatch(pattern, m, true, delimiter)
	}

	return Match(kind, pattern, m)
}
