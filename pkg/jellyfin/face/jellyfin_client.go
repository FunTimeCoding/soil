package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
	"github.com/funtimecoding/soil/pkg/jellyfin/library"
	"github.com/funtimecoding/soil/pkg/jellyfin/session"
)

type JellyfinClient interface {
	Libraries(x context.Context) ([]*library.Library, error)
	SearchItems(
		x context.Context,
		term string,
		types []string,
		page int,
		pageSize int,
	) ([]*item.Item, int, error)
	Item(
		x context.Context,
		identifier string,
	) (*item.Item, error)
	Episodes(
		x context.Context,
		seriesIdentifier string,
	) ([]*item.Item, error)
	Tracks(
		x context.Context,
		albumIdentifier string,
	) ([]*item.Item, error)
	Sessions(x context.Context) ([]*session.Session, error)
	Play(
		x context.Context,
		sessionIdentifier string,
		itemIdentifiers []string,
		playCommand string,
		startPositionTicks int64,
	) error
	PlaybackCommand(
		x context.Context,
		sessionIdentifier string,
		command string,
		seekPositionTicks int64,
	) error
	SetVolume(
		x context.Context,
		sessionIdentifier string,
		level int,
	) error
	Reachable(x context.Context) error
	Address() string
	Close()
}
