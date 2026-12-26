package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/types/resolve_reference"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/identifier"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/move_engine"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/relocation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"path/filepath"
)

func (s *Service) moveSymbolsBody(
	v *view.View,
	directory string,
	packagePath string,
	symbols []string,
	filePath string,
	targetPackagePath string,
	targetFile string,
	create bool,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)

	if packagePath == targetPackagePath {
		return commit.FailValidation(
			r,
			"source and target package are the same",
		)
	}

	if filePath != "" && len(symbols) > 0 {
		return commit.FailValidation(r, "pass symbols or file, not both")
	}

	if filePath == "" && len(symbols) == 0 {
		return commit.FailValidation(r, "pass symbols or file")
	}

	all, set, e := v.ReferenceLoad(
		directory,
		packagePath,
		targetPackagePath,
		func(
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
		},
	)

	if e != nil {
		return nil, e
	}

	p := symbol_locator.FindPackage(all, packagePath)

	if p == nil {
		return commit.FailValidation(
			r,
			fmt.Sprintf("package not found: %s", packagePath),
		)
	}

	if filePath != "" {
		full := filePath

		if !filepath.IsAbs(full) {
			full = filepath.Join(directory, filePath)
		}

		file := symbol_locator.FindSyntaxFile(set, p, full)

		if file == nil {
			return commit.FailValidation(
				r,
				fmt.Sprintf("file not found in %s: %s", packagePath, filePath),
			)
		}

		symbols, e = move_engine.FileSymbols(file)

		if e != nil {
			return commit.FailValidation(r, e.Error())
		}
	}

	unique := make(map[string]bool)

	for _, name := range symbols {
		if unique[name] {
			return commit.FailValidation(
				r,
				fmt.Sprintf("duplicate symbol: %s", name),
			)
		}

		unique[name] = true
	}

	entries, message := move_engine.SymbolEntries(
		all,
		p,
		packagePath,
		symbols,
		targetFile,
	)

	if message != "" {
		return commit.FailValidation(r, message)
	}

	if message := move_engine.CheckMethodSet(entries); message != "" {
		return commit.FailValidation(r, message)
	}

	references := make(map[*relocation.Entry][]resolve_reference.Reference)

	for _, entry := range entries {
		references[entry] = resolve.FindAllReferences(all, entry.Object)
	}

	move_engine.FlipReferenced(entries, references)
	target := symbol_locator.FindPackage(all, targetPackagePath)

	if target == nil && !create {
		return commit.FailValidation(
			r,
			fmt.Sprintf(
				"target package not found: %s - pass create to create it",
				targetPackagePath,
			),
		)
	}

	newNames := make(map[string]string)

	for _, entry := range entries {
		if previous, taken := newNames[entry.NewName]; taken {
			return commit.FailValidation(
				r,
				fmt.Sprintf(
					"%s and %s both move as %s",
					previous,
					entry.Symbol,
					entry.NewName,
				),
			)
		}

		newNames[entry.NewName] = entry.Symbol

		if target != nil {
			if f := identifier.CheckScopeCollision(
				target,
				entry.NewName,
			); f != nil {
				return commit.FailValidation(r, f.Error())
			}
		}
	}

	plan := relocation.NewPlan()
	plan.Set = set
	plan.All = all
	plan.Source = p
	plan.Target = target
	plan.Entries = entries
	plan.PackagePath = packagePath
	plan.TargetPackagePath = targetPackagePath

	if message := move_engine.Prepare(plan, nil); message != "" {
		return commit.FailValidation(r, message)
	}

	var external []relocation.QualifiedReference

	for _, entry := range entries {
		if !entry.Flipped {
			continue
		}

		if capture := move_engine.EmbeddedRenames(
			all,
			entry.Object,
			entry.NewName,
			plan.Renames,
		); capture != "" {
			return commit.FailValidation(r, capture)
		}
	}

	for _, entry := range entries {
		for _, f := range references[entry] {
			if move_engine.MovedContains(entries, f.Ident.Pos()) {
				if entry.Flipped {
					plan.Renames[f.Ident] = entry.NewName
				}

				continue
			}

			external = append(
				external,
				relocation.QualifiedReference{
					Reference: f,
					NewName:   entry.NewName,
				},
			)
		}
	}

	qualifications, blocked := move_engine.Qualifications(
		set,
		external,
		packagePath,
		targetPackagePath,
		plan.TargetPackageName,
	)

	if qualifications == nil {
		return commit.FailValidation(r, blocked)
	}

	plan.Qualifications = qualifications

	return move_engine.Finish(r, plan, out)
}
