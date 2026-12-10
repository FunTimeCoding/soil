package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/mattermost/mattermost/server/public/model"
	"time"
)

type MattermostPostReadingClient interface {
	Enrich(
		x context.Context,
		v []*post.Post,
	) error
	FindPost(
		x context.Context,
		identifier string,
	) (*model.Post, error)
	MustPosts(
		x context.Context,
		h *model.Channel,
		since time.Time,
	) []*post.Post
	MustRecentPosts(
		x context.Context,
		h *model.Channel,
		limit int,
	) []*post.Post
	PostHasReaction(
		x context.Context,
		p *model.Post,
		reaction string,
	) (bool, error)
	Posts(
		x context.Context,
		h *model.Channel,
		since time.Time,
	) ([]*post.Post, error)
	Reactions(
		x context.Context,
		p *model.Post,
	) ([]*model.Reaction, error)
	RecentPosts(
		x context.Context,
		h *model.Channel,
		limit int,
	) ([]*post.Post, error)
	SearchPosts(
		x context.Context,
		t *model.Team,
		terms string,
	) (*model.PostList, error)
	Thread(
		x context.Context,
		p *model.Post,
	) ([]*post.Post, error)
	UserThreads(
		x context.Context,
		u *model.User,
		t *model.Team,
		o model.GetUserThreadsOpts,
	) (*model.Threads, error)
}
