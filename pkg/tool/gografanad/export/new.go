package export

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/exported"
	"slices"
)

func New(
	identifier string,
	model map[string]any,
	home bool,
) (*exported.Exported, error) {
	var m request.Dashboard

	if e := notation.DecodeBytes(notation.Marshal(model), &m); e != nil {
		return nil, fmt.Errorf("read dashboard model %s: %w", identifier, e)
	}

	slices.SortStableFunc(m.Panels, byPosition)
	result := dashboard.New(identifier)
	result.Title = m.Title
	result.Home = home
	var dropped []string

	for _, p := range m.Panels {
		kept, notes := fromPanel(p)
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
