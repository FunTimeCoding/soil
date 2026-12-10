package expansion

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/panel"
)

func size(p *panel.Panel) (int, int) {
	width, height := KindSize(p.Kind())

	if p.Width != "" {
		width = constant.Widths[p.Width]
	}

	return width, height
}
