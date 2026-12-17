package chroma

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
)

func (c *Client) DeleteIdentifiers(
	x context.Context,
	l v2.Collection,
	i ...v2.DocumentID,
) {
	c.Delete(x, l, v2.WithIDs(i...))
}
