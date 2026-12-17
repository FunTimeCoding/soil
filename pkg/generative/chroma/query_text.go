package chroma

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
)

func (c *Client) QueryText(
	x context.Context,
	l v2.Collection,
	t string,
) v2.QueryResult {
	return c.Query(x, l, v2.WithQueryTexts(t))
}
