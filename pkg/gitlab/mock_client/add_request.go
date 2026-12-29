package mock_client

import "github.com/funtimecoding/soil/pkg/gitlab/merge_request"

func (c *Client) AddRequest(r *merge_request.Request) {
	c.requests = append(c.requests, r)
}
