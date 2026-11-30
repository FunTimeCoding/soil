package example

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/console"
	"time"
)

func Post() {
	a := argument.NewSimple("discord-post")
	a.ParseSimple()
	channel := snowflake.MustParse(a.RequiredPositional(0, "CHANNEL"))
	c := discord.NewEnvironment()
	defer c.Close()
	start := time.Now().Add(-time.Minute)
	var posted []*message.Message

	for _, text := range []string{
		"client test 1 of 3",
		"client test 2 of 3",
		"client test 3 of 3",
	} {
		posted = append(posted, c.MustPostSimple(channel, text))
	}

	c.MustReply(posted[0], "client test reply to 1")
	c.MustReact(posted[1], "👍")

	for _, m := range c.MustMessages(channel, start) {
		console.Line(m.Format(constant.DiscordFormat))
	}
}
