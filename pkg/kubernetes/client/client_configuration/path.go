package client_configuration

import (
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func Path(home string) string {
	return system.HomePath(home, systemConstant.KubernetesConfigurationPath)
}
