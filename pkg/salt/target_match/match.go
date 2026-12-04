package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
)

func Match(
	kind string,
	target string,
	m *minion.Minion,
) constant.Truth {
	switch kind {
	case constant.MatchGlob:
		return booleanTruth(globMatch(target, m.Identifier))
	case constant.MatchPcre:
		return pcreMatch(target, m.Identifier)
	case constant.MatchList:
		return booleanTruth(listMatch(target, m.Identifier))
	case constant.MatchGrain:
		return grainMatch(target, m, false, constant.GrainDelimiter)
	case constant.MatchGrainPcre:
		return grainMatch(target, m, true, constant.GrainDelimiter)
	case constant.MatchCompound, "":
		return compound(target, m)
	}

	return constant.TruthUnknown
}
