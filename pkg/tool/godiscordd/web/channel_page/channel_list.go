package channel_page

import (
	"cmp"
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"slices"
)

func (p *Page) channelList() gomponents.Node {
	sorted := slices.Clone(p.view.Channels)
	slices.SortStableFunc(
		sorted,
		func(
			a discord.GuildChannel,
			b discord.GuildChannel,
		) int {
			return cmp.Compare(a.Position(), b.Position())
		},
	)
	var nodes []gomponents.Node

	for _, c := range sorted {
		if c.ParentID() == nil && readable(c) {
			nodes = append(nodes, p.channelLink(c))
		}
	}

	for _, category := range sorted {
		if category.Type() != discord.ChannelTypeGuildCategory {
			continue
		}

		var links []gomponents.Node

		for _, c := range sorted {
			if c.ParentID() != nil && *c.ParentID() == category.ID() &&
				readable(c) {
				links = append(links, p.channelLink(c))
			}
		}

		if len(links) == 0 {
			continue
		}

		nodes = append(
			nodes,
			html.Div(
				html.Class(constant.CategoryClass),
				gomponents.Text(category.Name()),
			),
		)
		nodes = append(nodes, links...)
	}

	return html.Div(
		html.Class(constant.ChannelListClass),
		gomponents.Group(nodes),
	)
}
