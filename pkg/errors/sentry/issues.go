package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
	"github.com/funtimecoding/soil/pkg/errors/sentry/validate"
	"net/url"
)

func (c *Client) Issues(
	x context.Context,
	organization string,
	projectIdentifier string,
	period string,
) ([]*issue.Issue, error) {
	validate.Contains(constant.Periods, period)
	query := url.Values{}
	query.Set("project", projectIdentifier)
	query.Set("query", constant.UnresolvedFilter)

	if period != "" {
		query.Set("statsPeriod", period)
	}

	result, e := readAll[response.Issue](
		x,
		c.basic,
		fmt.Sprintf("organizations/%s/issues", organization),
		query,
	)

	if e != nil {
		return nil, e
	}

	return issue.NewSlice(result), nil
}
