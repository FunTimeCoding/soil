package imports

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/types/import_decision"
	"github.com/funtimecoding/soil/pkg/source/types/import_entry"
	"github.com/funtimecoding/soil/pkg/source/types/import_view"
	"maps"
	"slices"
)

func decideCollisions(v *import_view.View) []*import_decision.Decision {
	nameGroups := make(map[string][]*import_entry.Entry)

	for _, e := range v.Entries {
		if e.Stays && e.Declared != constant.ConstantPackage {
			nameGroups[e.Declared] = append(nameGroups[e.Declared], e)
		}
	}

	names := slices.Sorted(maps.Keys(nameGroups))
	chosen := make(map[string]bool)

	for _, name := range names {
		if len(nameGroups[name]) > 1 {
			chosen[name] = true
		}
	}

	var result []*import_decision.Decision

	for _, name := range names {
		if group := nameGroups[name]; len(group) > 1 {
			result = append(result, decideCollision(v, name, group, chosen)...)
		}
	}

	return result
}
