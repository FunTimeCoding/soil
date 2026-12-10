package jellyfin

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/jellyfin/constant"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
	"net/url"
)

func (c *Client) Episodes(
	x context.Context,
	seriesIdentifier string,
) ([]*item.Item, error) {
	v := url.Values{}
	v.Set("Fields", constant.ItemFields)
	result, _, e := queryItems(
		x,
		c.basic.Rejecting(),
		fmt.Sprintf("/Shows/%s/Episodes", seriesIdentifier),
		v,
	)

	return result, e
}
