package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/discord/example"
	mattermost "github.com/funtimecoding/soil/pkg/chat/mattermost/example"
	telegram "github.com/funtimecoding/soil/pkg/chat/telegram/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			example.Status(x)

			if false {
				example.Post(x)
				example.Latest(x)
				mattermost.Posts(x)
				mattermost.DeleteTwice(x)
				mattermost.Paging(x)
				mattermost.Latest(x)
				example.DeleteLoop(x)
				mattermost.Team(x)
				mattermost.Dialog(x)
				mattermost.Support(x)
				mattermost.Post(x)
				telegram.OllamaSession(x)
				telegram.OllamaReply(x)
				telegram.Update(x)
				telegram.Echo(x)
				telegram.User(x)
			}
		},
	)
}
