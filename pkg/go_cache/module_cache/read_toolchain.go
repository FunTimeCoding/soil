package module_cache

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"golang.org/x/mod/modfile"
	"os"
	"runtime"
	"strings"
)

func readToolchain(
	path string,
	code map[string]bool,
) error {
	b, e := os.ReadFile(path)

	if e != nil {
		return e
	}

	m, f := modfile.Parse(path, b, nil)

	if f != nil {
		return f
	}

	var versions []string

	if m.Go != nil {
		versions = append(versions, m.Go.Version)
	}

	if m.Toolchain != nil {
		versions = append(
			versions,
			strings.TrimPrefix(m.Toolchain.Name, constant.ToolchainNamePrefix),
		)
	}

	for _, v := range versions {
		k, okay := key(
			constant.ToolchainPath,
			fmt.Sprintf(
				constant.ToolchainVersionForm,
				v,
				runtime.GOOS,
				runtime.GOARCH,
			),
		)

		if okay {
			code[k] = true
		}
	}

	return nil
}
