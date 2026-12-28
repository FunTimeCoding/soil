package reference

import (
	"fmt"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/index/xref"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"
	"path/filepath"
)

func (s *Service) FileReferences(
	directory string,
	packagePath string,
	filePath string,
) (*output.Results, *result.FileReferences, error) {
	v := s.workspace.Refresh()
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

	p := symbol_locator.FindPackage(all, packagePath)

	if p == nil {
		r.AddConcern(
			concern.NewFile(
				constant.ConcernValidation,
				fmt.Sprintf("package not found: %s", packagePath),
				"",
				false,
			),
		)

		return r, nil, nil
	}

	full := filePath

	if !filepath.IsAbs(full) {
		full = filepath.Join(directory, filePath)
	}

	file := symbol_locator.FindSyntaxFile(set, p, full)

	if file == nil {
		r.AddConcern(
			concern.NewFile(
				constant.ConcernValidation,
				fmt.Sprintf("file not found in %s: %s", packagePath, filePath),
				"",
				false,
			),
		)

		return r, nil, nil
	}

	symbols := expandFileQuerySymbols(file)

	if len(symbols) == 0 {
		r.AddConcern(
			concern.NewFile(
				constant.ConcernValidation,
				"file declares no top-level symbols",
				"",
				false,
			),
		)

		return r, nil, nil
	}

	var entries []*references.References
	var i *xref.Index

	if !s.workspace.Full() {
		i = v.Snapshot(directory).References()
	}

	for _, q := range symbols {
		declaration, _, f := symbol_locator.FindDeclaration(
			all,
			packagePath,
			q.Name,
			q.Receiver,
		)

		if f != nil {
			r.AddConcern(
				concern.NewFile(
					constant.ConcernValidation,
					f.Error(),
					"",
					false,
				),
			)

			return r, nil, nil
		}

		name := q.Name

		if q.Receiver != "" {
			name = join.Empty(q.Receiver, constant.MemberSeparator, q.Name)
		}

		locations := referenceLocations(directory, all, set, declaration, full)

		if i != nil {
			locations = indexedLocations(
				directory,
				i,
				all,
				set,
				packagePath,
				declaration,
				full,
			)
		}

		entries = append(entries, references.New(name, locations))
	}

	report := result.NewFileReferences(filePath, entries)

	if i != nil {
		broken, f := v.UnreadDependents(directory, packagePath)

		if f != nil {
			return nil, nil, f
		}

		report.Unloaded = unloadedPackages(broken)
	}

	return r, report, nil
}
