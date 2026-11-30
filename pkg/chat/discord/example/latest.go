package example

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord"
	"github.com/funtimecoding/soil/pkg/console"
)

func Latest() {
	a := argument.NewSimple("discord-latest")
	a.ParseSimple()
	channel := snowflake.MustParse(a.RequiredPositional(0, "CHANNEL"))
	c := discord.NewEnvironment()
	defer c.Close()

	for _, m := range c.MustRecentMessages(channel, 10) {
		console.Line(m.Format(constant.DiscordFormat))
	}
}
