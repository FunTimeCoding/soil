package jira

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/client"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/service_client"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	host string,
	user string,
	token string,
	o ...Option,
) *Client {
	errors.ExitMissing(host, "host")
	errors.ExitMissing(user, "user")
	errors.ExitMissing(token, "token")
	p := stall_client.New().Build()
	result := &Client{
		client: client.New(
			jira.BasicAuthTransport{Username: user, Password: token},
			host,
			p.ExchangeClient().Transport,
		),
		basic:   basic.New(locator.New(host), user, token),
		service: service_client.New(host, user, token, p.ExchangeClient()),
		pool:    p,
		locator: locator.New(host).String(),
		user:    user,
	}

	for _, p := range o {
		p(result)
	}

	if len(result.closedStatus) == 0 {
		result.closedStatus = []string{constant.JiraClosed}
	}

	return result
}
