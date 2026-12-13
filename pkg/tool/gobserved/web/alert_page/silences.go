package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Silences(o *overview.Overview) gomponents.Node {
	var active []gomponents.Node
	var permanent []gomponents.Node

	for _, s := range o.Silences {
		if s.IsPermanent() {
			permanent = append(permanent, silenceRow(s))

			continue
		}

		active = append(active, silenceRow(s))
	}

	var nodes []gomponents.Node

	if len(active) > 0 {
		nodes = append(
			nodes,
			html.Details(
				html.Open(),
				html.Summary(
					gomponents.Text(fmt.Sprintf("%d silences", len(active))),
				),
				table.New().Headerless().Rows(active).Node(),
			),
		)
	}

	if len(permanent) > 0 {
		nodes = append(
			nodes,
			html.Details(
				html.Summary(
					gomponents.Text(fmt.Sprintf("%d permanent", len(permanent))),
				),
				table.New().Headerless().Rows(permanent).Node(),
			),
		)
	}

	return html.Div(nodes...)
}
