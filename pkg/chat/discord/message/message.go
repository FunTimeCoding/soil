package message

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"time"
)

type Message struct {
	Identifier snowflake.ID
	Channel    snowflake.ID
	Author     string
	Content    string
	Create     time.Time
	Raw        *discord.Message
}
