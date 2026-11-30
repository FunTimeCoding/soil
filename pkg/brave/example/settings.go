package example

import (
	"github.com/funtimecoding/soil/pkg/brave/helper"
	"github.com/funtimecoding/soil/pkg/system"
)

func settings() string {
	return helper.SettingsPath(system.Home())
}
