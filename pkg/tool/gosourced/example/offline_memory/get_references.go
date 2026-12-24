package offline_memory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/client"
)

func (c *Client) GetReferences(
	context.Context,
	[]string,
) ([]client.PathReference, error) {
	return nil, nil
}
