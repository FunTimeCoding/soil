package component

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func LeaseTable(
	v []*lease.Lease,
	empty string,
) gomponents.Node {
	hostColumn := AnyHost(v)
	columns := []string{
		constant.AddressHeader,
		constant.HardwareHeader,
		constant.HostnameHeader,
	}

	if hostColumn {
		columns = append(columns, constant.HostHeader)
	}

	columns = append(columns, constant.SeenHeader)
	rows := make([]gomponents.Node, 0, len(v))

	for _, e := range v {
		rows = append(
			rows,
			html.Tr(
				html.Td(gomponents.Text(e.Address)),
				html.Td(html.Small(gomponents.Text(e.HardwareAddress))),
				html.Td(gomponents.Text(e.Hostname)),
				gomponents.If(hostColumn, HostCell(e.HostKind, e.HostName)),
				layout.TimeCell(e.ObserveTime),
			),
		)
	}

	return table.New(columns...).Rows(rows).Empty(empty).Node()
}
