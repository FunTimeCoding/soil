package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/panel"
)

func GitPanel(v *panel.Panel) server.GitPanel {
	result := server.GitPanel{Kind: v.Kind(), Title: v.Title(), Query: v.Query}

	if v.Legend != "" {
		result.Legend = new(v.Legend)
	}

	if v.Unit != "" {
		result.Unit = new(v.Unit)
	}

	if len(v.Thresholds) > 0 {
		result.Thresholds = new(map[string]float64(v.Thresholds))
	}

	if len(v.Columns) > 0 {
		var columns []server.Column

		for _, c := range v.Columns {
			columns = append(
				columns,
				server.Column{Label: c.Key, Name: c.Value},
			)
		}

		result.Columns = &columns
	}

	return result
}
