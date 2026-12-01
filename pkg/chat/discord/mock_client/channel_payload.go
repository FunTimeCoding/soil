package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

type channelPayload struct {
	Identifier snowflake.ID        `json:"id"`
	Guild      snowflake.ID        `json:"guild_id"`
	Name       string              `json:"name"`
	Type       discord.ChannelType `json:"type"`
	Parent     *snowflake.ID       `json:"parent_id,omitempty"`
}
