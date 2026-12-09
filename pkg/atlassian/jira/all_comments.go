package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) allComments(
	x context.Context,
	key string,
) ([]*jira.Comment, error) {
	var result []*jira.Comment
	startAt := 0

	for {
		p, e := c.commentPage(x, key, startAt)

		if e != nil {
			return nil, e
		}

		result = append(result, p.Comments...)

		if startAt+p.MaxResults >= p.Total {
			break
		}

		startAt += p.MaxResults
	}

	return result, nil
}
