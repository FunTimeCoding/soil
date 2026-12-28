package reference

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"
)

func libraryReferences(
	v *view.View,
	directory string,
	packagePath string,
	symbol string,
	receiver string,
) (*output.Results, *references.References, error) {
	r := output.NewResults(directory)
	all, broken, set, e := v.LenientDependentPackages(directory, packagePath)

	if e != nil {
		return nil, nil, e
	}

	declaration, _, f := symbol_locator.FindDeclaration(
		all,
		packagePath,
		symbol,
		receiver,
	)

	if f != nil {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, f.Error(), "", false),
		)

		return r, nil, nil
	}

	result := references.New(
		symbol,
		referenceLocations(directory, all, set, declaration, ""),
	)
	result.Unloaded = unloadedPackages(broken)

	return r, result, nil
}
