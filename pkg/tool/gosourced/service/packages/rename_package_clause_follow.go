package packages

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) renamePackageClauseFollow(
	v *view.View,
	directory string,
	packagePath string,
	newName string,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	all, set, e := v.ImportersLoad(directory, packagePath, false)

	if e != nil {
		return nil, e
	}

	oldName := symbol_locator.ImportedName(all, packagePath)
	qualifiers, taken := collectPackageQualifiers(
		all,
		set,
		packagePath,
		oldName,
		newName,
	)

	if taken != "" {
		return commit.FailValidation(r, taken)
	}

	decorations := syntax_decoration.NewSet()
	e = decorateQualifiers(r, decorations, set, qualifiers, oldName, newName)

	if e != nil {
		return nil, e
	}

	names := resolve.NewNames(all)
	names.Override(packagePath, newName)

	return r, syntax_decoration.Restore(decorations, names, nil, out)
}
