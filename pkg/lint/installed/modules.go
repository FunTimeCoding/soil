package installed

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"golang.org/x/mod/modfile"
	"os"
	"path/filepath"
)

func modules(parent string) map[string]string {
	result := make(map[string]string)
	entries, e := os.ReadDir(parent)

	if e != nil {
		return result
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		directory := filepath.Join(parent, entry.Name())
		b, f := system.ReadBytes(directory, goModConstant.ModFile)

		if f != nil {
			continue
		}

		if p := modfile.ModulePath(b); p != "" {
			result[p] = directory
		}
	}

	return result
}
