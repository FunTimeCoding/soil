package utilization

import (
	"context"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"runtime"
)

func rawCredential(x context.Context, home string) string {
	switch runtime.GOOS {
	case systemConstant.Darwin:
		return keychainRaw(x)
	case systemConstant.Linux:
		return fileRaw(home)
	default:
		return ""
	}
}
