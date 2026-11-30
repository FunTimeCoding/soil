package secure_shell

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
)

func KnownHostsPath(home string) string {
	return system.HomePath(
		home,
		constant.SecureShellConfigurationDirectory,
		constant.KnownHostsFile,
	)
}
