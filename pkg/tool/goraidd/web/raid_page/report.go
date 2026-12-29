package raid_page

import (
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_report"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/component"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Report(
	r *raid.Raid,
	v *raid_report.Report,
) gomponents.Node {
	path := component.RaidReportPath(r.Identifier)

	if v.Pending {
		return html.Div(
			html.ID(constant.ReportElement),
			extended.Get(path),
			extended.Trigger(constant.ReportRefresh),
			extended.Swap("outerHTML"),
			html.P(
				html.Aria("busy", "true"),
				gomponents.Text(
					"The report is being made. It can take a few minutes, and you can leave this page.",
				),
			),
		)
	}

	return html.Div(
		html.ID(constant.ReportElement),
		reportState(r, v),
		reportButton(r, v, path),
	)
}
