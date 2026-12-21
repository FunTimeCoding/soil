package grafana_dashboard

import (
	"fmt"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/markup/ordered_map"
	"github.com/funtimecoding/soil/pkg/markup/ordered_map/entry"
	"github.com/funtimecoding/soil/pkg/notation"
)

func panelColumns(
	title string,
	transformations []*request.Transformation,
) (ordered_map.OrderedMap, []string) {
	if len(transformations) == 0 {
		return nil, nil
	}

	notKept := []string{fmt.Sprintf("%s: transformations not kept", title)}

	if len(transformations) != 2 ||
		transformations[0].Identifier != grafanaConstant.FilterTransformation ||
		transformations[1].Identifier != grafanaConstant.OrganizeTransformation {
		return nil, notKept
	}

	var filter request.FilterOptions
	var organize request.OrganizeOptions

	if notation.DecodeBytes(
		notation.Marshal(transformations[0].Options),
		&filter,
	) != nil || notation.DecodeBytes(
		notation.Marshal(transformations[1].Options),
		&organize,
	) != nil || filter.Include == nil {
		return nil, notKept
	}

	var result ordered_map.OrderedMap

	for _, label := range filter.Include.Names {
		name, okay := organize.Rename[label]

		if !okay {
			name = label
		}

		result = append(result, entry.New(label, name))
	}

	return result, nil
}
