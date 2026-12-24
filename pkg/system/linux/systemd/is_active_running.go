package systemd

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
)

func (c *Client) IsActiveRunning(name string) bool {
	s := show.Parse(show.Properties(c.ShowOutput(name)))

	if s.ActiveState == constant.SystemdActiveState &&
		s.SubState == constant.SystemdRunningSubState {
		return true
	}

	return false
}
