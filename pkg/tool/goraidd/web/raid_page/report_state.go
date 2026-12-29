package raid_page

import (
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_report"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/report_page"
	"github.com/funtimecoding/soil/pkg/web/component"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func reportState(
	r *raid.Raid,
	v *raid_report.Report,
) gomponents.Node {
	switch {
	case v.Failure != "":
		return component.Alert(v.Failure)
	case v.File != "":
		return html.P(
			html.A(
				html.Href(report_page.Path(v.File)),
				gomponents.Text("Open the report"),
			),
		)
	case r.Running:
		return html.P(
			gomponents.Text(
				"This raid is running. Its report is made once it is over.",
			),
		)
	case !v.Available:
		return html.P(
			gomponents.Text(
				"No report: the detailed logs of this raid are gone, they are kept for 14 days.",
			),
		)
	default:
		return gomponents.Group(nil)
	}
}
