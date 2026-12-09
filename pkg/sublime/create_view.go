package sublime

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/sublime/view"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) CreateView(
	x context.Context,
	title string,
	content string,
	syntax string,
) (*view.View, error) {
	var result *view.View

	if e := c.requester.Notation(
		request.New(http.MethodPost, "/views").WithContext(x).WithNotation(
			map[string]string{
				"title":   title,
				"content": content,
				"syntax":  syntax,
			},
		),
		&result,
	); e != nil {
		return view.Stub(), fmt.Errorf("create view: %w", e)
	}

	return result, nil
}
