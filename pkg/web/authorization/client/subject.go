package client

import "net/http"

func (c *Client) Subject(r *http.Request) string {
	if u := c.User(r); u != nil {
		return u.Subject
	}

	return ""
}
