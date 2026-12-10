package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
)

func (c *Client) Lists(x context.Context) ([]*list.List, error) {
	var result []*list.List
	p := 1

	for {
		r, e := c.ListsPage(x, p)

		if e != nil {
			return nil, e
		}

		result = append(result, r.Items...)

		if p >= r.LastPage {
			break
		}

		p++
	}

	return result, nil
}
