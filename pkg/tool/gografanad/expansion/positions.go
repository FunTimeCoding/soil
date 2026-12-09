package expansion

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/panel"
)

func positions(panels []*panel.Panel) []*request.Position {
	var result []*request.Position
	x, y, rowHeight := 0, 0, 0

	for _, p := range panels {
		width, height := size(p.Kind())

		if x+width > grafanaConstant.GridWidth {
			x = 0
			y += rowHeight
			rowHeight = 0
		}

		result = append(result, request.NewPosition(x, y, width, height))
		x += width
		rowHeight = max(rowHeight, height)
	}

	return result
}
