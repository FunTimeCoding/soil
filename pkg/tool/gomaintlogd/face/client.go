package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
)

type Client interface {
	GetEntries(
		x context.Context,
		f *entry_filter.Filter,
	) ([]client.EntryResponse, error)
	PostEntry(
		x context.Context,
		b client.PostEntryRequest,
	) (*client.EntryResponse, error)
	UpdateEntry(
		x context.Context,
		identifier int,
		b client.UpdateEntryRequest,
	) (*client.EntryResponse, error)
	DeleteEntry(
		x context.Context,
		identifier int,
	) error
	GetStatus(x context.Context) (*client.StatusResponse, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
