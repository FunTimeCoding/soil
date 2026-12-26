package pattern

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/pattern/literals"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/pattern_site"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func (s *Service) FindLiterals(
	directory string,
	packagePath string,
	name string,
) (*output.Results, *result.Literals, error) {
	v := s.workspace.Refresh()
	r := output.NewResults(directory)
	all, set, e := v.DependentPackages(directory, packagePath)

	if e != nil {
		return nil, nil, e
	}

	declaration, _, f := symbol_locator.FindDeclaration(
		all,
		packagePath,
		name,
		"",
	)

	if f != nil {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, f.Error(), "", false),
		)

		return r, nil, nil
	}

	named, structure := symbol_locator.NamedStruct(declaration)

	if structure == nil {
		r.AddConcern(
			concern.NewFile(
				constant.ConcernValidation,
				fmt.Sprintf("%s is not a struct type in %s", name, packagePath),
				"",
				false,
			),
		)

		return r, nil, nil
	}

	found := literals.Report(all, set, named, structure, packagePath)
	contents := map[string][]byte{}
	var entries []*pattern_site.Entry

	for _, site := range found.Sites {
		entry, g := literals.Entry(directory, set, contents, site, site.Shape)

		if g != nil {
			return nil, nil, g
		}

		entries = append(entries, entry)
	}

	return r, result.NewLiterals(
		name,
		found.Total,
		found.OwnPackage,
		found.Expected,
		literals.GroupEntries(entries),
	), nil
}
