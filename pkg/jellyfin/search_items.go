package jellyfin

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/jellyfin/constant"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
	"net/url"
	"strings"
)

func (c *Client) SearchItems(
	x context.Context,
	term string,
	types []string,
	page int,
	pageSize int,
) ([]*item.Item, int, error) {
	if page < 1 {
		page = 1
	}

	if pageSize < 1 {
		pageSize = 25
	}

	params := url.Values{}
	params.Set("Recursive", "true")
	params.Set("Fields", constant.ItemFields)
	params.Set("Limit", fmt.Sprint(pageSize))
	params.Set("StartIndex", fmt.Sprint((page-1)*pageSize))

	if term != "" {
		params.Set("SearchTerm", term)
	}

	if len(types) > 0 {
		params.Set("IncludeItemTypes", strings.Join(types, ","))
	}

	return queryItems(x, c.basic, "/Items", params)
}
