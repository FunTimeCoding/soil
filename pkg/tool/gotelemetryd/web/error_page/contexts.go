package error_page

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"maps"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"slices"
)

func Contexts(v map[string]map[string]any) gomponents.Node {
	var result []gomponents.Node

	for _, k := range slices.Sorted(maps.Keys(v)) {
		b, e := json.MarshalIndent(v[k], "", "  ")
		errors.Panic(e)
		result = append(
			result,
			html.H3(gomponents.Text(k)),
			html.Pre(gomponents.Text(string(b))),
		)
	}

	return gomponents.Group(result)
}
