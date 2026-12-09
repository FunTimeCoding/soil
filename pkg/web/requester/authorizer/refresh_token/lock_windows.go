//go:build windows

package refresh_token

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"os"
)

func Lock(directory string) (func(), error) {
	if e := os.MkdirAll(directory, constant.TokenCacheDirectoryMode); e != nil {
		return nil, e
	}

	return func() {}, nil
}
