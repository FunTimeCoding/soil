package discord_server

import "github.com/disgoorg/snowflake/v2"

type channelPayload struct {
	Identifier snowflake.ID `json:"id"`
	Type       int          `json:"type"`
}
