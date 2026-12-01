package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) EditMeta(key string) (*jira.EditMetaInfo, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	if _, e := c.Issue(key); e != nil {
		return nil, e
	}

	return &jira.EditMetaInfo{}, nil
}
