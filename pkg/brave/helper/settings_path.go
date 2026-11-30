package helper

import (
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func SettingsPath(home string) string {
	return system.HomePath(home, constant.BraveSettings)
}
