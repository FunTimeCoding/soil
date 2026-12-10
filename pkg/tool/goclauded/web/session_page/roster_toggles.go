package session_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
	"github.com/funtimecoding/soil/pkg/web/component"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"slices"
)

func RosterToggles(
	identifier string,
	cruise bool,
	labels []label.Label,
	alert string,
) gomponents.Node {
	mark := Event(identifier, constant.RosterTogglesPart)
	lit := allowed(labels)
	nodes := []gomponents.Node{
		html.ID(mark),
		html.Class(webConstant.ClusterClass),
		toggle(identifier, mark, constant.CruiseToggle, cruise),
	}

	for _, t := range constant.AllowToggles {
		nodes = append(
			nodes,
			toggle(identifier, mark, t, slices.Contains(lit, t)),
		)
	}

	return html.Div(append(nodes, component.Alert(alert))...)
}
