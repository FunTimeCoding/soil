package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
	"net/url"
	"strconv"
)

func (c *Client) IssueEvents(
	x context.Context,
	organization string,
	identifier string,
	query string,
	limit int,
	cursor string,
) (*page.Page[response.Event], error) {
	q := url.Values{}
	q.Set("full", "1")

	if query != "" {
		q.Set("query", query)
	}

	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}

	return readPage[response.Event](
		x,
		c.basic,
		fmt.Sprintf(
			"organizations/%s/issues/%s/events",
			organization,
			identifier,
		),
		q,
		cursor,
	)
}
