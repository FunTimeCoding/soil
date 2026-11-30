package discord

import (
	"context"
	"fmt"
	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(o ...Option) *Client {
	result := &Client{
		context: context.Background(),
		host:    constant.DiscordHost,
	}

	for _, p := range o {
		p(result)
	}

	if result.token == "" {
		panic("token required")
	}

	l := locator.New(result.host).Path(constant.DiscordApiPath, rest.Version)

	if result.insecure {
		l.Insecure()
	}

	b := stall_client.New()

	if result.verbose {
		b.Verbose()
	}

	result.pool = b.Build()
	result.client = rest.New(
		rest.NewClient(
			result.token,
			rest.WithHTTPClient(result.pool.Client()),
			rest.WithURL(l.String()),
			rest.WithUserAgent(
				fmt.Sprintf(
					constant.DiscordUserAgent,
					disgo.GitHub,
					disgo.Version,
				),
			),
		),
		rest.WithDefaultAllowedMentions(
			discord.AllowedMentions{
				Parse: []discord.AllowedMentionType{
					discord.AllowedMentionTypeUsers,
				},
				RepliedUser: true,
			},
		),
	)

	return result
}
