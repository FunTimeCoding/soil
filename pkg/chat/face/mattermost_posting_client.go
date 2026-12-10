package face

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
	"time"
)

type MattermostPostingClient interface {
	Clear(
		x context.Context,
		h *model.Channel,
	) (int, error)
	ClearOld(
		x context.Context,
		h *model.Channel,
		cutoff time.Time,
		keep int,
	) (int, int, error)
	DeletePost(
		x context.Context,
		p *model.Post,
	) error
	EditPost(
		x context.Context,
		p *model.Post,
		message string,
	) (*model.Post, error)
	MustDeletePost(
		x context.Context,
		p *model.Post,
	)
	MustPost(
		x context.Context,
		p *model.Post,
	) *model.Post
	MustPostDefault(
		x context.Context,
		text string,
	) *model.Post
	MustPostSimple(
		x context.Context,
		h *model.Channel,
		text string,
	) *model.Post
	MustReply(
		x context.Context,
		h *model.Channel,
		m *model.Post,
		text string,
	) *model.Post
	Post(
		x context.Context,
		p *model.Post,
	) (*model.Post, error)
	PostDefault(
		x context.Context,
		text string,
	) (*model.Post, error)
	PostSimple(
		x context.Context,
		h *model.Channel,
		text string,
	) (*model.Post, error)
	React(
		x context.Context,
		p *model.Post,
		emoji string,
	) error
	Reply(
		x context.Context,
		h *model.Channel,
		m *model.Post,
		text string,
	) (*model.Post, error)
	WipePrefix(
		x context.Context,
		h *model.Channel,
		prefix string,
	)
}
