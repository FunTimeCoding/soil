package reference

import (
	"github.com/funtimecoding/soil/pkg/source/inventory/module"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/caller_count"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/reference/module_callers"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
)

func readCallers(
	v *view.View,
	m module.Module,
	declares bool,
	packagePath string,
	typeName string,
) (*module_callers.Callers, error) {
	loaded, broken, _, e := v.LenientDependentPackages(m.Directory, packagePath)

	if e != nil {
		return nil, e
	}

	if len(loaded) == 0 && len(broken) == 0 {
		return nil, nil
	}

	subject, f := findType(loaded, broken, packagePath, typeName)

	if f != nil {
		return nil, f
	}

	result := module_callers.New(m.Name, declares, subject)
	result.Counts = caller_count.Count(loaded, subject)
	result.Unloaded = unloadedPackages(broken)

	return result, nil
}
