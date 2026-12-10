package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
	"github.com/funtimecoding/soil/pkg/jellyfin/library"
	"github.com/funtimecoding/soil/pkg/jellyfin/session"
)

type Client struct {
	failures  *failure.Failure
	Failure   error
	Closed    int
	items     []*item.Item
	libraries []*library.Library
	sessions  []*session.Session
}
