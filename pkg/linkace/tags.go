package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
)

func (c *Client) Tags(x context.Context) ([]*tag.Tag, error) {
	var result []*tag.Tag
	p := 1

	for {
		r, e := c.TagsPage(x, p)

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
