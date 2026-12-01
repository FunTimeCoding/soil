package channel_page

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func guildPill(
	g *discord.OAuth2Guild,
	current bool,
) gomponents.Node {
	face := gomponents.Text(initials(g.Name))

	if icon := stillIcon(g); icon != "" {
		face = html.Img(html.Src(icon), html.Alt(g.Name))
	}

	return html.A(
		html.Class(constant.PillClass),
		html.Href(GuildPath(g.ID)),
		html.Title(g.Name),
		gomponents.If(
			current,
			gomponents.Attr(webConstant.CurrentAttribute, "true"),
		),
		face,
	)
}
