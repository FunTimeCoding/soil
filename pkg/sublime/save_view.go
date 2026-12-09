package sublime

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) SaveView(
	x context.Context,
	identifier int,
	path string,
) error {
	r, e := c.requester.Send(
		request.New(http.MethodPost, fmt.Sprintf("/views/%d/save", identifier)).
			WithContext(x).
			WithNotation(map[string]string{"file_path": path}),
	)

	if e != nil {
		return fmt.Errorf("save view: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
