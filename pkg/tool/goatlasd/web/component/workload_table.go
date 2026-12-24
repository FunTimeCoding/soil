package component

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func WorkloadTable(
	v []*workload.Workload,
	hostColumn bool,
	empty string,
) gomponents.Node {
	scoped := AnyScope(v)
	columns := []string{constant.NameHeader}

	if scoped {
		columns = append(columns, constant.ScopeHeader)
	}

	if hostColumn {
		columns = append(columns, constant.HostHeader)
	}

	columns = append(columns, constant.SourceHeader, constant.SeenHeader)
	rows := make([]gomponents.Node, 0, len(v))

	for _, p := range v {
		rows = append(
			rows,
			html.Tr(
				html.Td(gomponents.Text(p.Name)),
				gomponents.If(scoped, html.Td(gomponents.Text(p.Scope))),
				gomponents.If(hostColumn, HostCell(p.HostKind, p.HostName)),
				html.Td(html.Small(gomponents.Text(p.Source))),
				layout.TimeCell(p.ObserveTime),
			),
		)
	}

	return table.New(columns...).Rows(rows).Empty(empty).Node()
}
