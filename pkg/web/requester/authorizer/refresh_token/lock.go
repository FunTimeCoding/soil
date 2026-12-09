//go:build !windows

package refresh_token

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"os"
	"path/filepath"
	"syscall"
)

func Lock(directory string) (func(), error) {
	if e := os.MkdirAll(directory, constant.TokenCacheDirectoryMode); e != nil {
		return nil, e
	}

	f, e := os.OpenFile(
		filepath.Join(directory, constant.TokenLockName),
		os.O_CREATE|os.O_RDWR,
		constant.TokenCacheMode,
	)

	if e != nil {
		return nil, e
	}

	if g := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); g != nil {
		errors.LogClose(f)

		return nil, g
	}

	return func() { errors.LogClose(f) }, nil
}
