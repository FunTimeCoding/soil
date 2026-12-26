package grafana_dashboard

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/reading"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/exported"
	"slices"
)

func Export(
	identifier string,
	model map[string]any,
	home bool,
) (*exported.Exported, error) {
	var m request.Dashboard

	if e := notation.DecodeBytes(notation.Marshal(model), &m); e != nil {
		return nil, fmt.Errorf("read dashboard model %s: %w", identifier, e)
	}

	panels := reading.Panels(&m)
	slices.SortStableFunc(panels, comparePosition)
	result := dashboard.New(identifier)
	result.Title = m.Title
	result.Home = home
	var dropped []string

	for _, p := range panels {
		kept, notes := importPanel(p)
		dropped = append(dropped, notes...)

		if kept != nil {
			result.Panels = append(result.Panels, kept)
		}
	}

	file, f := Dump(result)

	if f != nil {
		return nil, fmt.Errorf("write dashboard file %s: %w", identifier, f)
	}

	return exported.New(file, dropped), nil
}
