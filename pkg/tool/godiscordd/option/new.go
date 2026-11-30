package option

import (
	"github.com/funtimecoding/soil/pkg/chat/discord"
	"github.com/funtimecoding/soil/pkg/chat/face"
)

func New() *Discord {
	return &Discord{
		Discord: func() face.DiscordClient {
			return discord.NewEnvironment()
		},
	}
}
