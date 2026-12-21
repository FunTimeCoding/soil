package playbook_text

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"maps"
	"slices"
	"strconv"
)

func dump(v any) string {
	switch x := v.(type) {
	case map[string]any:
		var parts []string

		for _, k := range slices.Sorted(maps.Keys(x)) {
			parts = append(parts, join.Empty(quote(k), ": ", dump(x[k])))
		}

		return join.Empty("{", join.CommaSpace(parts), "}")
	case []any:
		var parts []string

		for _, item := range x {
			parts = append(parts, dump(item))
		}

		return join.Empty("[", join.CommaSpace(parts), "]")
	case string:
		return quote(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	case nil:
		return "null"
	}

	return quote(join.Empty())
}
