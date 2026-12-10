package session_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) Toggles(alert string) gomponents.Node {
	return gomponents.Group(
		[]gomponents.Node{
			RosterToggles(
				p.view.Detail.Identifier,
				p.view.CruiseGrace > 0,
				p.view.Labels,
				alert,
			),
			html.P(
				html.Class(webConstant.AbsentClass),
				gomponents.Text(
					join.Space(
						constant.CruiseToggle,
						cruiseState(p.view.Cruise, p.view.CruiseGrace),
					),
				),
			),
		},
	)
}
