package reference

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
)

func findType(
	loaded []*packages.Package,
	broken []*packages.Package,
	packagePath string,
	typeName string,
) (*types.Named, error) {
	declaring := func(p *packages.Package) bool {
		return p.PkgPath == packagePath
	}

	if !slices.ContainsFunc(loaded, declaring) {
		if i := slices.IndexFunc(broken, declaring); i >= 0 {
			return nil, resolve.LoadFailure(broken[i], broken[i].Errors[0])
		}
	}

	o, _, e := symbol_locator.FindDeclaration(loaded, packagePath, typeName, "")

	if e != nil {
		return nil, validation.New("%s", e.Error())
	}

	result := named_type.Declared(o)

	if result == nil {
		return nil, validation.New(
			"%s in %s is not a type",
			typeName,
			packagePath,
		)
	}

	return result, nil
}
