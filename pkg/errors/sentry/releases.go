package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"strconv"
)

func (c *Client) Releases(
	x context.Context,
	organization string,
	query string,
	limit int,
) ([]response.Release, error) {
	q := map[string]string{}

	if query != "" {
		q["query"] = query
	}

	if limit > 0 {
		q["per_page"] = strconv.Itoa(limit)
	}

	var result []response.Release

	if e := c.basic.Get(
		x,
		fmt.Sprintf("organizations/%s/releases", organization),
		q,
		&result,
	); e != nil {
		return nil, e
	}

	return result, nil
}
