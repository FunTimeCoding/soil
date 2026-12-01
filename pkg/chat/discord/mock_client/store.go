package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) store(p *channelPayload) {
	var u discord.UnmarshalChannel
	notation.MustDecodeBytes(notation.Marshal(p), &u, false)
	c.channels[p.Guild] = append(
		c.channels[p.Guild],
		u.Channel.(discord.GuildChannel),
	)
}
