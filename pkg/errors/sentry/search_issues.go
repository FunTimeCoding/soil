package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
	"net/url"
	"strconv"
)

func (c *Client) SearchIssues(
	x context.Context,
	organization string,
	query string,
	project string,
	limit int,
	cursor string,
) (*page.Page[response.Issue], error) {
	q := url.Values{}

	if query != "" {
		q.Set("query", query)
	}

	if project != "" {
		q.Set("project", project)
	}

	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}

	return readPage[response.Issue](
		x,
		c.basic,
		fmt.Sprintf("organizations/%s/issues", organization),
		q,
		cursor,
	)
}
