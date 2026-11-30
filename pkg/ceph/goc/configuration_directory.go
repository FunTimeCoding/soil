package goc

import (
	"github.com/funtimecoding/soil/pkg/ceph/constant"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func ConfigurationDirectory(home string) string {
	return system.HomePath(
		home,
		systemConstant.ConfigurationPath,
		constant.CephPath,
	)
}
