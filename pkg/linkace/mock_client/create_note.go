package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/note"
)

func (c *Client) CreateNote(
	_ context.Context,
	_ int,
	_ string,
) (*note.Note, error) {
	return nil, c.Failure
}
