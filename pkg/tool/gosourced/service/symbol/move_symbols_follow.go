package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/move_engine"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/relocation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"path"
)

func (s *Service) moveSymbolsFollow(
	v *view.View,
	directory string,
	packagePath string,
	symbols []string,
	filePath string,
	targetPackagePath string,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	objects := func(
		loaded []*packages.Package,
		loadedSet *token.FileSet,
	) []types.Object {
		return move_engine.MovedObjects(
			directory,
			loaded,
			loadedSet,
			packagePath,
			symbols,
			filePath,
		)
	}
	all, set, e := v.ReferenceLoad(directory, packagePath, "", objects)

	if e != nil {
		return nil, e
	}

	var external []relocation.QualifiedReference

	for _, o := range objects(all, set) {
		for _, f := range resolve.FindAllReferences(all, o) {
			position := set.Position(f.Ident.Pos())

			if !system.Encloses(directory, position.Filename) {
				continue
			}

			external = append(
				external,
				relocation.QualifiedReference{Reference: f, NewName: o.Name()},
			)
		}
	}

	if len(external) == 0 {
		return r, nil
	}

	targetPackageName := symbol_locator.ImportedName(all, targetPackagePath)

	if targetPackageName == "" {
		targetPackageName = path.Base(targetPackagePath)
	}

	qualifications, blocked := move_engine.Qualifications(
		set,
		external,
		packagePath,
		targetPackagePath,
		targetPackageName,
	)

	if qualifications == nil {
		return commit.FailValidation(r, blocked)
	}

	decorations := syntax_decoration.NewSet()
	e = move_engine.ApplyQualifications(
		r,
		decorations,
		set,
		qualifications,
		targetPackagePath,
	)

	if e != nil {
		return nil, e
	}

	names := resolve.NewNames(all)
	names.Override(targetPackagePath, targetPackageName)

	return r, syntax_decoration.Restore(decorations, names, nil, out)
}
