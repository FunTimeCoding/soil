package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) AddProject(p *jira.Project) {
	c.projects = append(c.projects, p)
}
