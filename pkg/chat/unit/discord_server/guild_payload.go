package discord_server

import "github.com/disgoorg/snowflake/v2"

type guildPayload struct {
	Identifier snowflake.ID `json:"id"`
	Name       string       `json:"name"`
}
