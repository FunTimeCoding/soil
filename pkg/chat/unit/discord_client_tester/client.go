package discord_client_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/discord"
	"github.com/funtimecoding/soil/pkg/web"
)

func (o *Tester) Client(address string) *discord.Client {
	o.t.Helper()
	result := discord.New(
		discord.WithHost(web.TrimScheme(address)),
		discord.WithInsecure(),
		discord.WithToken("test-token"),
	)
	o.t.Cleanup(result.Close)

	return result
}
