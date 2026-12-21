package grafana_dashboard

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel"
)

func setTitle(
	p *panel.Panel,
	kind string,
	title string,
) {
	switch kind {
	case constant.StatKind:
		p.Stat = title
	case constant.TableKind:
		p.Table = title
	case constant.LogsKind:
		p.Logs = title
	case constant.SeriesKind:
		p.Series = title
	}
}
