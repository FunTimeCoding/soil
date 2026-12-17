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
			example.Status()

			if false {
				example.Post()
				example.Latest()
				mattermost.Posts(x)
				mattermost.DeleteTwice(x)
				mattermost.Paging(x)
				mattermost.Latest(x)
				example.DeleteLoop()
				mattermost.Team(x)
				mattermost.Dialog(x)
				mattermost.Support(x)
				mattermost.Post(x)
				telegram.OllamaSession(x)
				telegram.OllamaReply(x)
				telegram.Update()
				telegram.Echo()
				telegram.User()
			}
		},
	)
}
