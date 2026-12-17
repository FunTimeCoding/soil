package jira

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/board_limit"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
)

func (c *Client) BoardLimits(
	x context.Context,
	identifier int,
) ([]*board_limit.Limit, error) {
	b, e := c.Board(x, board_query.New().Identifier(identifier))

	if e != nil {
		return nil, e
	}

	o, f := c.BoardConfiguration(x, identifier)

	if f != nil {
		return nil, f
	}

	if o.ColumnConfig.ConstraintType != constant.JiraIssueCountType {
		return nil, fmt.Errorf(
			"unexpected constraint type: %s",
			o.ColumnConfig.ConstraintType,
		)
	}

	var result []*board_limit.Limit

	for _, column := range o.ColumnConfig.Columns {
		if column.Min == 0 && column.Max == 0 {
			continue
		}

		result = append(
			result,
			board_limit.New(b.Name, column.Name, column.Max),
		)
	}

	return result, nil
}
