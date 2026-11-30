package discord

import (
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func NewEnvironment(o ...Option) *Client {
	return New(
		append(
			[]Option{
				WithToken(
					environment.Required(constant.DiscordTokenEnvironment),
				),
			},
			o...,
		)...,
	)
}
