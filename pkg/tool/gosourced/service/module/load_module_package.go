package module

import (
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"go/types"
)

func loadModulePackage(
	v *view.View,
	directory string,
	packagePath string,
) *types.Package {
	o := option.New(directory, v.Tags(directory))
	o.Strict = true
	all, _, e := resolve.Load(o, packagePath)

	if e != nil {
		return nil
	}

	for _, loaded := range all {
		if loaded.PkgPath == packagePath && loaded.Types != nil {
			return loaded.Types
		}
	}

	return nil
}
