package inventory

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"golang.org/x/mod/modfile"
	"path/filepath"
)

func (i *Inventory) Requiring(directory string) []string {
	active, e := system.ReadBytes(directory, goModConstant.ModFile)

	if e != nil {
		return nil
	}

	modulePath := modfile.ModulePath(active)
	root := filepath.Clean(directory)
	var result []string

	for _, m := range i.Modules {
		other := filepath.Clean(m.Directory)

		if other == root {
			continue
		}

		content, f := system.ReadBytes(other, goModConstant.ModFile)

		if f != nil {
			continue
		}

		parsed, g := modfile.Parse(goModConstant.ModFile, content, nil)

		if g != nil {
			continue
		}

		for _, r := range parsed.Require {
			if r.Mod.Path == modulePath {
				result = append(result, other)

				break
			}
		}
	}

	return result
}
