package directory_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/metric"
	"github.com/funtimecoding/soil/pkg/web/component/highlight"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) row(m *metric.Metric) gomponents.Node {
	return html.Tr(
		html.Td(html.Code(highlight.New(m.Name, p.terms...).Node())),
		html.Td(gomponents.Text(m.Type)),
		layout.ClampCell(m.Help),
		html.Td(p.users(m)),
	)
}
