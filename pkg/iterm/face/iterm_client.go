package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/iterm/history"
	"github.com/funtimecoding/soil/pkg/iterm/screen"
	"github.com/funtimecoding/soil/pkg/iterm/session"
)

type ItermClient interface {
	Sessions(x context.Context) ([]*session.Session, error)
	CreateTab(x context.Context) (*session.Session, error)
	ReadScreen(
		x context.Context,
		identifier string,
	) (*screen.Screen, error)
	ReadHistory(
		x context.Context,
		identifier string,
		count int,
	) (*history.History, error)
	SendText(
		x context.Context,
		identifier string,
		text string,
	) error
	SendKey(
		x context.Context,
		identifier string,
		key string,
	) error
	SetTabColor(
		x context.Context,
		sessionIdentifier string,
		red int,
		green int,
		blue int,
	) error
	SetTabTitle(
		x context.Context,
		tabIdentifier string,
		title string,
	) error
	Address() string
	face.Reachable
	Close()
}
