package jellyfin

import (
	"context"
	"github.com/funtimecoding/soil/pkg/jellyfin/library"
	"github.com/funtimecoding/soil/pkg/jellyfin/response"
)

func (c *Client) Libraries(x context.Context) ([]*library.Library, error) {
	var out response.Libraries
	e := c.basic.Get(x, "/Library/MediaFolders", nil, &out)

	if e != nil {
		return nil, e
	}

	result := make([]*library.Library, len(out.Items))

	for i, r := range out.Items {
		result[i] = library.New(r.Identifier, r.Name, r.CollectionType)
	}

	return result, nil
}
