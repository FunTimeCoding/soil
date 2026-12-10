package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
	"net/url"
	"strconv"
)

func (c *Client) SearchEvents(
	x context.Context,
	organization string,
	query string,
	project string,
	limit int,
	cursor string,
) (*page.Page[response.EventRow], error) {
	q := url.Values{}

	for _, f := range constant.EventFields {
		q.Add("field", f)
	}

	q.Set("sort", constant.SortNewestFirst)

	if query != "" {
		q.Set("query", query)
	}

	if project != "" {
		q.Set("project", project)
	}

	if limit > 0 {
		q.Set("per_page", strconv.Itoa(limit))
	}

	if cursor != "" {
		q.Set(constant.Cursor, cursor)
	}

	var answer response.EventSearch
	next, e := c.basic.GetPage(
		x,
		fmt.Sprintf("organizations/%s/events", organization),
		q,
		&answer,
	)

	if e != nil {
		return nil, e
	}

	return &page.Page[response.EventRow]{Items: answer.Rows, Next: next}, nil
}
