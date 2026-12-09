package sublime

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/sublime/view"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) EditView(
	x context.Context,
	identifier int,
	old string,
	new string,
	all bool,
) (*view.View, error) {
	var result *view.View

	if e := c.requester.Notation(
		request.New(http.MethodPut, fmt.Sprintf("/views/%d", identifier)).
			WithContext(x).
			WithNotation(
				map[string]any{
					"old_string":  old,
					"new_string":  new,
					"replace_all": all,
				},
			),
		&result,
	); e != nil {
		return view.Stub(), fmt.Errorf("edit view: %w", e)
	}

	return result, nil
}
