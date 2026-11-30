package service

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
)

func New(home string) *Client {
	return &Client{userAgents: system.HomePath(home, constant.UserLaunchAgents)}
}
