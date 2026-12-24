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
	offset := 0

	for {
		p, e := c.commentPage(x, key, offset)

		if e != nil {
			return nil, e
		}

		result = append(result, p.Comments...)

		if offset+p.MaxResults >= p.Total {
			break
		}

		offset += p.MaxResults
	}

	return result, nil
}
