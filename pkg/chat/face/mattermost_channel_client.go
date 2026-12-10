package face

import (
	"context"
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
		identifier string,
	) (*model.Channel, error)
	ChannelByName(
		x context.Context,
		t *model.Team,
		name string,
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
	DefaultChannel() *model.Channel
	DefaultTeam() *model.Team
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
		identifier string,
	) *model.Channel
	MustChannelByName(
		x context.Context,
		t *model.Team,
		name string,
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
	MustTeam(
		x context.Context,
		name string,
	) *model.Team
	MustTeamChannel(
		x context.Context,
		name string,
	) *model.Channel
	MustTeams(
		x context.Context,
		userIdentifier string,
	) []*model.Team
	MustUpdateChannelHeader(
		x context.Context,
		h *model.Channel,
		prefix string,
		text string,
		separator string,
	) *model.Channel
	SearchChannels(
		x context.Context,
		t *model.Team,
		query string,
	) ([]*model.Channel, error)
	Team(
		x context.Context,
		name string,
	) (*model.Team, error)
	TeamChannel(
		x context.Context,
		name string,
	) (*model.Channel, error)
	Teams(
		x context.Context,
		userIdentifier string,
	) ([]*model.Team, error)
	UpdateChannelHeader(
		x context.Context,
		h *model.Channel,
		prefix string,
		text string,
		separator string,
	) (*model.Channel, error)
}
