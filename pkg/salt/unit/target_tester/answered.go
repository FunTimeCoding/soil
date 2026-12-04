package target_tester

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/target_match"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"maps"
	"slices"
)

func (s *Tester) answered(
	kind string,
	target string,
	t constant.Truth,
) []string {
	s.t.Helper()
	result := []string{}

	for _, identifier := range slices.Sorted(maps.Keys(s.facts.Grains)) {
		if target_match.Match(kind, target, minion.New(identifier, s.facts)) == t {
			result = append(result, identifier)
		}
	}

	return result
}
