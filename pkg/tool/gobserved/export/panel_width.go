package export

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/expansion"
)

func panelWidth(
	p *request.Panel,
	kind string,
) (string, []string) {
	if p.Position == nil {
		return "", nil
	}

	width, height := expansion.KindSize(kind)
	var dropped []string

	if p.Position.Height != height {
		dropped = append(
			dropped,
			fmt.Sprintf(
				"%s: height %d, the format draws %d",
				p.Title,
				p.Position.Height,
				height,
			),
		)
	}

	if p.Position.Width == width {
		return "", dropped
	}

	for name, columns := range constant.Widths {
		if columns == p.Position.Width {
			return name, dropped
		}
	}

	return "", append(
		dropped,
		fmt.Sprintf(
			"%s: width %d not quarter, third, half or full",
			p.Title,
			p.Position.Width,
		),
	)
}
