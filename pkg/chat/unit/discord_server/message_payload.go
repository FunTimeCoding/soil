package discord_server

import "github.com/disgoorg/snowflake/v2"

type messagePayload struct {
	Identifier snowflake.ID `json:"id"`
	Channel    snowflake.ID `json:"channel_id"`
	Content    string       `json:"content"`
}
