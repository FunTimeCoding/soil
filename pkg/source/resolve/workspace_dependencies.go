package resolve

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"golang.org/x/tools/go/packages"
)

func workspaceDependencies(p *packages.Package) []string {
	directory := packageDirectory(p)

	if directory == "" {
		return nil
	}

	v, e := packages.Load(
		&packages.Config{Mode: constant.DependencyMode, Dir: directory},
		p.PkgPath,
	)

	if e != nil {
		return nil
	}

	var result []string
	packages.Visit(
		v,
		nil,
		func(d *packages.Package) {
			if d.PkgPath == p.PkgPath || !inWorkspace(d.Module) {
				return
			}

			if x := packageDirectory(d); x != "" {
				result = append(result, x)
			}
		},
	)

	return result
}
