package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/mattermost/mattermost/server/public/model"
)

type MattermostChannelClient interface {
	AllChannels(
		x context.Context,
		limit int,
		offset int,
	) ([]*model.ChannelWithTeamData, error)
	Channel(
		x context.Context,
		q *channel_query.Query,
	) (*model.Channel, error)
	ChannelUsers(
		x context.Context,
		h *model.Channel,
	) ([]*model.User, error)
	Channels(
		x context.Context,
		t *model.Team,
		u *model.User,
	) ([]*model.Channel, error)
	DefaultChannel(x context.Context) (*model.Channel, error)
	DefaultTeam(x context.Context) (*model.Team, error)
	DirectMessage(
		x context.Context,
		u *model.User,
		text string,
	) (*model.Post, error)
	MustAllChannels(
		x context.Context,
		limit int,
		offset int,
	) []*model.ChannelWithTeamData
	MustChannel(
		x context.Context,
		q *channel_query.Query,
	) *model.Channel
	MustChannelUsers(
		x context.Context,
		h *model.Channel,
	) []*model.User
	MustChannels(
		x context.Context,
		t *model.Team,
		u *model.User,
	) []*model.Channel
	MustDirectMessage(
		x context.Context,
		u *model.User,
		text string,
	) *model.Post
	MustSetChannelHeaderSegment(
		x context.Context,
		h *model.Channel,
		prefix string,
		text string,
		separator string,
	) *model.Channel
	MustTeam(
		x context.Context,
		name string,
	) *model.Team
	MustTeams(
		x context.Context,
		userIdentifier string,
	) []*model.Team
	SearchChannels(
		x context.Context,
		t *model.Team,
		query string,
	) ([]*model.Channel, error)
	SetChannelHeader(
		x context.Context,
		h *model.Channel,
		header string,
	) (*model.Channel, error)
	SetChannelHeaderSegment(
		x context.Context,
		h *model.Channel,
		prefix string,
		text string,
		separator string,
	) (*model.Channel, error)
	Team(
		x context.Context,
		name string,
	) (*model.Team, error)
	Teams(
		x context.Context,
		userIdentifier string,
	) ([]*model.Team, error)
}
