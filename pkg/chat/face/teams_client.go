package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/channel"
	"github.com/funtimecoding/soil/pkg/chat/teams/chat"
	"github.com/funtimecoding/soil/pkg/chat/teams/destination"
	"github.com/funtimecoding/soil/pkg/chat/teams/member"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
	"github.com/funtimecoding/soil/pkg/chat/teams/team"
	"github.com/funtimecoding/soil/pkg/chat/teams/user"
)

type TeamsClient interface {
	ChannelMessages(
		x context.Context,
		team string,
		channel string,
		limit int,
	) ([]*message.Message, error)
	Channels(
		x context.Context,
		team string,
	) ([]*channel.Channel, error)
	ChatMessages(
		x context.Context,
		chat string,
		limit int,
	) ([]*message.Message, error)
	Chats(
		x context.Context,
		limit int,
	) ([]*chat.Chat, error)
	Close()
	CreateChat(
		x context.Context,
		kind string,
		users []string,
		topic string,
	) (*chat.Chat, error)
	Me(x context.Context) (*user.User, error)
	Members(
		x context.Context,
		d *destination.Destination,
	) ([]*member.Member, error)
	Post(
		x context.Context,
		d *destination.Destination,
		text string,
		mentioned []*member.Member,
	) (*message.Message, error)
	Reachable(x context.Context) error
	Replies(
		x context.Context,
		team string,
		channel string,
		identifier string,
		limit int,
	) ([]*message.Message, error)
	Teams(x context.Context) ([]*team.Team, error)
	User(
		x context.Context,
		identifier string,
	) (*user.User, error)
	Users(
		x context.Context,
		query string,
		limit int,
	) ([]*user.User, error)
}
