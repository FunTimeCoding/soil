package go_cache

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"os"
	"path/filepath"
)

func Directory() string {
	if d := environment.Optional(constant.CacheEnvironment); d != "" {
		return d
	}

	d, e := os.UserCacheDir()
	errors.PanicOnError(e)

	return filepath.Join(d, constant.CacheDirectory)
}
