package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) CreateMeta(string) (*jira.CreateMetaInfo, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return &jira.CreateMetaInfo{}, nil
}
