package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/panel_query"
)

func PanelQueries(v []*panel_query.PanelQuery) []server.PanelQuery {
	result := []server.PanelQuery{}

	for _, q := range v {
		result = append(
			result,
			server.PanelQuery{Title: q.Title, Kind: q.Kind, Query: q.Query},
		)
	}

	return result
}
