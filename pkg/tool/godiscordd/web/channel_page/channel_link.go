package channel_page

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) channelLink(c discord.GuildChannel) gomponents.Node {
	return html.A(
		html.Class(constant.ChannelLinkClass),
		html.Href(ChannelPath(p.view.Guild, c.ID())),
		gomponents.If(
			p.view.Channel != nil && p.view.Channel.ID() == c.ID(),
			gomponents.Attr(webConstant.CurrentAttribute, "true"),
		),
		gomponents.Text(c.Name()),
	)
}
