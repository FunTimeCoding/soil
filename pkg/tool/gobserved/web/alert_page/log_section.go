package alert_page

import (
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func logSection(
	title string,
	rows []gomponents.Node,
	empty string,
) gomponents.Node {
	if len(rows) == 0 {
		return html.Section(html.H4(gomponents.Text(title)), absent(empty))
	}

	return html.Section(
		html.H4(gomponents.Text(title)),
		table.New().Headerless().Rows(rows).Node(),
	)
}
