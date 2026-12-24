package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func Detail(
	o *overview.Overview,
	fingerprint string,
	graph string,
	now time.Time,
) gomponents.Node {
	if !o.Read {
		return absent(constant.FirstReadPending)
	}

	a, _ := o.FindAlert(fingerprint)

	if a == nil {
		return html.Div(
			absent(constant.NoLongerFiring),
			html.P(link(webConstant.RootPath, constant.AlertsLinkText)),
		)
	}

	nodes := []gomponents.Node{
		alertFacts(a, o.Rule(fingerprint), now).Node(),
		detailLinks(a, graph),
	}

	if !a.Suppressed() {
		nodes = append(nodes, html.Div(silenceButtons(fingerprint)...))
	}

	var siblings []gomponents.Node

	for _, v := range o.Siblings(a) {
		siblings = append(siblings, siblingRow(v))
	}

	if len(siblings) > 0 {
		nodes = append(
			nodes,
			html.Details(
				html.Open(),
				html.Summary(
					gomponents.Text(
						fmt.Sprintf("%d more from this rule", len(siblings)),
					),
				),
				table.New().Headerless().Rows(siblings).Node(),
			),
		)
	}

	var silences []gomponents.Node

	for _, s := range o.AlertSilences(a) {
		silences = append(silences, silenceRow(s))
	}

	if len(silences) > 0 {
		nodes = append(
			nodes,
			html.Details(
				html.Open(),
				html.Summary(
					gomponents.Text(fmt.Sprintf("%d silences", len(silences))),
				),
				table.New().Headerless().Rows(silences).Node(),
			),
		)
	}

	return html.Div(nodes...)
}
