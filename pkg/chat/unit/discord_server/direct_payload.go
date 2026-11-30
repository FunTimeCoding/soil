package discord_server

import "github.com/disgoorg/snowflake/v2"

type directPayload struct {
	Recipient snowflake.ID `json:"recipient_id"`
}
