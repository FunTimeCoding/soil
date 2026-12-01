package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) BoardConfiguration(
	identifier int,
) (*jira.BoardConfiguration, error) {
	b, e := c.Board(identifier)

	if e != nil {
		return nil, e
	}

	return &jira.BoardConfiguration{ID: b.ID, Name: b.Name}, nil
}
