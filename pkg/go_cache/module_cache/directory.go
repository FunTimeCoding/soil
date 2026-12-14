package module_cache

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"os"
	"path/filepath"
)

func Directory() string {
	if d := environment.Optional(constant.ModuleCacheEnvironment); d != "" {
		return d
	}

	p := environment.Optional(constant.PathEnvironment)

	if p == "" {
		h, e := os.UserHomeDir()
		errors.PanicOnError(e)
		p = filepath.Join(h, constant.PathFolder)
	}

	return filepath.Join(
		filepath.SplitList(p)[0],
		constant.PackageFolder,
		constant.ModuleFolder,
	)
}
