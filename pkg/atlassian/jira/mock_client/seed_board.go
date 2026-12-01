package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) SeedBoard(
	identifier int,
	name string,
) *jira.Board {
	result := &jira.Board{ID: identifier, Name: name}
	c.boards = append(c.boards, result)

	return result
}
