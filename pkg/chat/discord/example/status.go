package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/discord"
	"github.com/funtimecoding/soil/pkg/console"
)

func Status(x context.Context) {
	c := discord.NewEnvironment()
	defer c.Close()
	console.Format("User: %s\n", c.MustMe(x).Username)

	for _, guild := range c.MustGuilds(x) {
		console.Format("Guild: %s %s\n", guild.ID, guild.Name)

		for _, channel := range c.MustChannels(x, guild.ID) {
			console.Format(
				"  Channel: %s %s %d\n",
				channel.ID(),
				channel.Name(),
				channel.Type(),
			)
		}
	}
}
