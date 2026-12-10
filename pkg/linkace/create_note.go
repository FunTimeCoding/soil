package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/note"
	"github.com/funtimecoding/soil/pkg/linkace/response"
)

func (c *Client) CreateNote(
	x context.Context,
	linkIdentifier int,
	text string,
) (*note.Note, error) {
	if _, e := c.Link(x, linkIdentifier); e != nil {
		return nil, e
	}

	var r response.Note

	if e := c.basic.Post(
		x,
		"notes",
		map[string]any{
			"link_id":    linkIdentifier,
			"note":       text,
			"visibility": 3,
		},
		&r,
	); e != nil {
		return nil, e
	}

	return note.New(r), nil
}
