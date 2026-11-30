package main

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/example"
	mattermost "github.com/funtimecoding/soil/pkg/chat/mattermost/example"
	telegram "github.com/funtimecoding/soil/pkg/chat/telegram/example"
)

func main() {
	example.Status()

	if false {
		example.Post()
		example.Latest()
		mattermost.Since()
		mattermost.DeleteTwice()
		mattermost.Paging()
		mattermost.Latest()
		example.DeleteLoop()
		mattermost.Team()
		mattermost.Dialog()
		mattermost.Support()
		mattermost.Post()
		telegram.OllamaSession()
		telegram.OllamaReply()
		telegram.Update()
		telegram.Echo()
		telegram.User()
	}
}
