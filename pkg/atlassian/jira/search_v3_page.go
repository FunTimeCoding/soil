package jira

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic/response"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (c *Client) searchV3Page(
	x context.Context,
	maximumResults int,
	nextPageToken string,
	query string,
	fields string,
	expand string,
) (*response.Search, error) {
	b := c.basic.Base().Copy().Base(constant.JiraBase).Path(
		constant.JiraSearch,
	).Set(
		webConstant.ParameterFields,
		fields,
	).SetInteger(constant.JiraMaximumResultsKey, maximumResults).Set(
		constant.JiraNextPageTokenKey,
		nextPageToken,
	).Set(constant.JiraQueryKey, query)

	if expand != "" {
		b = b.Set(constant.JiraExpandKey, expand)
	}

	var result response.Search

	if e := c.basic.Get(x, b.String(), &result); e != nil {
		return nil, e
	}

	return &result, nil
}
