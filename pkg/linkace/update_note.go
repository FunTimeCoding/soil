package linkace

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/linkace/note"
	"github.com/funtimecoding/soil/pkg/linkace/response"
)

func (c *Client) UpdateNote(
	x context.Context,
	identifier int,
	text string,
) (*note.Note, error) {
	var r response.Note

	if e := c.basic.Patch(
		x,
		fmt.Sprintf("notes/%d", identifier),
		map[string]any{"note": text},
		&r,
	); e != nil {
		return nil, e
	}

	return note.New(r), nil
}
