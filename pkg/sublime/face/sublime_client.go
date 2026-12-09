package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

type SublimeClient interface {
	Views(x context.Context) ([]*view.View, error)
	View(
		x context.Context,
		identifier int,
	) (*view.View, error)
	CreateView(
		x context.Context,
		title string,
		content string,
		syntax string,
	) (*view.View, error)
	EditView(
		x context.Context,
		identifier int,
		old string,
		new string,
		all bool,
	) (*view.View, error)
	OpenFile(
		x context.Context,
		path string,
	) (*view.View, error)
	SaveView(
		x context.Context,
		identifier int,
		path string,
	) error
	CloseView(
		x context.Context,
		identifier int,
	) error
	Address() string
	face.Reachable
	Close()
}
