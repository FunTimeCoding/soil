package channel_page

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) rail() gomponents.Node {
	var pills []gomponents.Node

	for i := range p.view.Guilds {
		g := &p.view.Guilds[i]
		pills = append(pills, guildPill(g, g.ID == p.view.Guild))
	}

	return html.Div(html.Class(constant.RailClass), gomponents.Group(pills))
}
