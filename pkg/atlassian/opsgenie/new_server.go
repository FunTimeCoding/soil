package opsgenie

import "github.com/funtimecoding/soil/pkg/atlassian/opsgenie/client"

func NewServer(
	userKey string,
	webHost string,
	address string,
) *Client {
	return &Client{
		webHost:    webHost,
		userClient: client.NewServer(userKey, address),
		teamKeys:   make(map[string]string),
	}
}
