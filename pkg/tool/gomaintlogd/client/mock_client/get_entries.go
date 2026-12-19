package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
)

func (c *Client) GetEntries(
	_ context.Context,
	_ *entry_filter.Filter,
) ([]client.EntryResponse, error) {
	return nil, c.Failure
}
