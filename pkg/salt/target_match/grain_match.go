package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"slices"
	"strings"
)

func grainMatch(
	target string,
	m *minion.Minion,
	regex bool,
	delimiter string,
) constant.Truth {
	root, _, found := strings.Cut(target, delimiter)

	if !found {
		return constant.TruthFalse
	}

	if !slices.Contains(m.Collected, root) {
		return constant.TruthUnknown
	}

	return booleanTruth(subdictionaryMatch(m.Grains, target, regex, delimiter))
}
