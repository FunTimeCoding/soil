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
	result := &Client{user: user}

	for _, f := range o {
		f(result)
	}

	if result.base == nil {
		result.base = locator.New(host)
	}

	p := stall_client.New().Build()
	result.client = client.New(
		jira.BasicAuthTransport{Username: user, Password: token},
		result.base,
		p.ExchangeClient().Transport,
	)
	result.basic = basic.New(result.base, user, token)
	result.service = service_client.New(
		result.base,
		user,
		token,
		p.ExchangeClient(),
	)
	result.pool = p
	result.locator = result.base.String()

	if len(result.closedStatus) == 0 {
		result.closedStatus = []string{constant.JiraClosed}
	}

	return result
}
