package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) exactBoard(
	x context.Context,
	name string,
) (*jira.Board, error) {
	var matches []*jira.Board
	o := &jira.BoardListOptions{Name: name}

	for {
		v, r, e := c.client.Board.GetAllBoardsWithContext(x, o)

		if e != nil {
			return nil, WrapError(r, e)
		}

		for i := range v.Values {
			if v.Values[i].Name == name {
				matches = append(matches, &v.Values[i])
			}
		}

		if v.IsLast || len(v.Values) == 0 {
			break
		}

		o.StartAt += len(v.Values)
	}

	switch len(matches) {
	case 0:
		return nil, not_found.New("board", name)
	case 1:
		return matches[0], nil
	default:
		return nil, ambiguous.Format(constant.JiraBoardAmbiguous, name)
	}
}
