package reference

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"
)

func (s *Service) FindReferences(
	directory string,
	packagePath string,
	symbol string,
	receiver string,
) (*output.Results, *references.References, error) {
	v := s.workspace.Refresh()

	if !v.Snapshot(directory).Covers(packagePath) {
		return libraryReferences(v, directory, packagePath, symbol, receiver)
	}

	r := output.NewResults(directory)
	pattern := packagePath

	if s.workspace.Full() {
		pattern = goModConstant.AllPackages
	}

	all, set, e := package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		pattern,
	)

	if e != nil {
		return nil, nil, e
	}

	declaration, _, e := symbol_locator.FindDeclaration(
		all,
		packagePath,
		symbol,
		receiver,
	)

	if e != nil {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, e.Error(), "", false),
		)

		return r, nil, nil
	}

	if s.workspace.Full() {
		locations := referenceLocations(directory, all, set, declaration, "")

		return r, references.New(symbol, locations), nil
	}

	locations := indexedLocations(
		directory,
		v.Snapshot(directory).References(),
		all,
		set,
		packagePath,
		declaration,
		"",
	)
	broken, e := v.UnreadDependents(directory, packagePath)

	if e != nil {
		return nil, nil, e
	}

	result := references.New(symbol, locations)
	result.Unloaded = unloadedPackages(broken)

	return r, result, nil
}
