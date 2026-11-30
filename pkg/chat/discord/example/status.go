package example

import (
	"github.com/funtimecoding/soil/pkg/chat/discord"
	"github.com/funtimecoding/soil/pkg/console"
)

func Status() {
	c := discord.NewEnvironment()
	defer c.Close()
	console.Format("User: %s\n", c.MustMe().Username)

	for _, guild := range c.MustGuilds() {
		console.Format("Guild: %s %s\n", guild.ID, guild.Name)

		for _, channel := range c.MustChannels(guild.ID) {
			console.Format(
				"  Channel: %s %s %d\n",
				channel.ID(),
				channel.Name(),
				channel.Type(),
			)
		}
	}
}
