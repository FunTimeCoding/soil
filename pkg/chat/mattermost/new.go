package mattermost

import (
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/user_map"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/mattermost/mattermost/server/public/model"
)

func New(o ...Option) *Client {
	result := &Client{keepAlive: constant.MattermostKeepAlive}

	for _, p := range o {
		p(result)
	}

	if result.user == nil {
		result.user = user_map.New(nil, []string{})
	}

	if result.host == "" {
		panic("host required")
	}

	if result.token == "" {
		panic("token required")
	}

	l := locator.New(result.host)

	if result.insecure {
		l.Insecure()
	}

	b := stall_client.New()

	if result.verbose {
		b.Verbose()
	}

	result.pool = b.Build()
	result.client = model.NewAPIv4Client(l.String())
	result.client.HTTPClient = result.pool.ExchangeClient()
	result.client.SetOAuthToken(result.token)

	return result
}
