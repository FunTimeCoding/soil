package grafana_dashboard

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel"
)

func size(p *panel.Panel) (int, int) {
	width, height := KindSize(p.Kind())

	if p.Width != "" {
		width = constant.Widths[p.Width]
	}

	return width, height
}
