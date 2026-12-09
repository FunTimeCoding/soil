package sublime

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/sublime/view"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) OpenFile(
	x context.Context,
	path string,
) (*view.View, error) {
	var result *view.View

	if e := c.requester.Notation(
		request.New(http.MethodPost, "/open").
			WithContext(x).
			WithNotation(map[string]string{"file_path": path}),
		&result,
	); e != nil {
		return view.Stub(), fmt.Errorf("open file: %w", e)
	}

	return result, nil
}
