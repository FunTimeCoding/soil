package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/user_map"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/mattermost/mattermost/server/public/model"
)

func New(o ...Option) *Client {
	x := context.Background()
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
	result.client.HTTPClient = result.pool.Client()
	result.client.SetOAuthToken(result.token)

	if result.teamName != "" {
		result.team = result.MustTeam(x, result.teamName)

		if result.channelName != "" {
			result.channel = result.MustChannel(
				x,
				channel_query.New().Team(result.team).Name(result.channelName),
			)
		}
	}

	result.MustRefreshSocket(x)

	return result
}
