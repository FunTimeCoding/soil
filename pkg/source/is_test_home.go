package source

import systemConstant "github.com/funtimecoding/soil/pkg/system/constant"

func IsTestHome(name string) bool {
	return name == systemConstant.UnitPath ||
		name == systemConstant.IntegrationPath
}
