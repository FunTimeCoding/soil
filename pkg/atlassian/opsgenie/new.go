package opsgenie

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/client"
	"github.com/funtimecoding/soil/pkg/errors"
)

func New(
	userKey string,
	teamKey string,
	webHost string,
) *Client {
	errors.FatalOnEmpty(userKey, "userKey")
	errors.FatalOnEmpty(webHost, "webHost")
	result := &Client{
		webHost:    webHost,
		userClient: client.New(userKey),
		teamKeys:   make(map[string]string),
	}

	if teamKey != "" {
		result.teamClient = client.New(teamKey)
	}

	return result
}
