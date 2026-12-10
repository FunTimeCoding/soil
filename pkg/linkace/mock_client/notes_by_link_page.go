package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/note"
	"github.com/funtimecoding/soil/pkg/linkace/page"
)

func (c *Client) NotesByLinkPage(
	_ context.Context,
	_ int,
	_ int,
) (*page.Page[*note.Note], error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &page.Page[*note.Note]{LastPage: 1}, nil
}
