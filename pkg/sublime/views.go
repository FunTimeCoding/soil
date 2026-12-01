package sublime

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/sublime/response"
	"github.com/funtimecoding/soil/pkg/sublime/view"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Views() ([]*view.View, error) {
	var result *response.Views

	if e := c.requester.Notation(request.Get("/views"), &result); e != nil {
		return nil, fmt.Errorf("list views: %w", e)
	}

	return result.Views, nil
}
