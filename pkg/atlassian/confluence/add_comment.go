package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/request"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) AddComment(
	x context.Context,
	pageIdentifier string,
	body string,
) error {
	return c.basic.PostOldPath(
		x,
		"/content",
		notation.Encode(request.NewComment(pageIdentifier, body), false),
	)
}
