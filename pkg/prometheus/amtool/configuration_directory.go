package amtool

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func ConfigurationDirectory(home string) string {
	return system.HomePath(
		home,
		systemConstant.ConfigurationPath,
		constant.AmtoolPath,
	)
}
