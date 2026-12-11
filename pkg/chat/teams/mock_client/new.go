package mock_client

import (
	"github.com/funtimecoding/soil/pkg/chat/teams/channel"
	"github.com/funtimecoding/soil/pkg/chat/teams/member"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
)

func New() *Client {
	result := &Client{
		channels:     map[string][]*channel.Channel{},
		messages:     map[string][]*message.Message{},
		replies:      map[string][]*message.Message{},
		chatMessages: map[string][]*message.Message{},
		chatMembers:  map[string][]*member.Member{},
	}

	return result
}
