package discord_server

import "github.com/disgoorg/snowflake/v2"

type userPayload struct {
	Identifier snowflake.ID `json:"id"`
	Username   string       `json:"username"`
}
