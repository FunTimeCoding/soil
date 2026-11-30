package utilization

import (
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"runtime"
)

func rawCredential(home string) string {
	switch runtime.GOOS {
	case systemConstant.Darwin:
		return keychainRaw()
	case systemConstant.Linux:
		return fileRaw(home)
	default:
		return ""
	}
}
