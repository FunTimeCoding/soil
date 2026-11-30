package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"
)

type Client interface {
	face.Reachable
	Address() string
	ListHostEntries(
		x context.Context,
		host string,
	) ([]client.Entry, error)
	GetEntryPassword(
		x context.Context,
		identifier string,
	) (string, error)
	Close()
}
