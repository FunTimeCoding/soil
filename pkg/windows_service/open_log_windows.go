//go:build windows

package windows_service

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/windows_service/constant"
	"os"
	"runtime/debug"
)

func openLog(stem string) error {
	path := join.Empty(stem, constant.LogExtension)

	if i, e := os.Stat(path); e == nil && i.Size() > constant.LogLimit {
		if f := os.Rename(
			path,
			join.Empty(stem, constant.PreviousLogExtension),
		); f != nil {
			return f
		}
	}

	f, e := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)

	if e != nil {
		return e
	}

	os.Stdout = f
	os.Stderr = f

	return debug.SetCrashOutput(f, debug.CrashOptions{})
}
