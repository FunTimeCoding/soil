package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/output"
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

func (s *Service) moveMethodsBody(
	v *view.View,
	directory string,
	packagePath string,
	typeName string,
	methods []string,
	targetPackagePath string,
	targetType string,
	targetFile string,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)

	if packagePath == targetPackagePath {
		return commit.FailValidation(
			r,
			"source and target package are the same",
		)
	}

	all, set, e := v.ReferenceLoad(
		directory,
		packagePath,
		targetPackagePath,
		func(
			loaded []*packages.Package,
			_ *token.FileSet,
		) []types.Object {
			return move_engine.MethodObjects(
				loaded,
				packagePath,
				typeName,
				methods,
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

	source := move_engine.NamedType(p, typeName)

	if source == nil {
		return commit.FailValidation(
			r,
			fmt.Sprintf("no named type %s in %s", typeName, packagePath),
		)
	}

	target := symbol_locator.FindPackage(all, targetPackagePath)

	if target == nil {
		return commit.FailValidation(
			r,
			fmt.Sprintf("target package not found: %s", targetPackagePath),
		)
	}

	destination := move_engine.NamedType(target, targetType)

	if destination == nil {
		return commit.FailValidation(
			r,
			fmt.Sprintf(
				"no named type %s in %s",
				targetType,
				targetPackagePath,
			),
		)
	}

	entries, message := move_engine.MethodEntries(
		set,
		p,
		source,
		methods,
		targetFile,
	)

	if message != "" {
		return commit.FailValidation(r, message)
	}

	receivers, message := move_engine.ReceiverIdentifiers(entries)

	if message != "" {
		return commit.FailValidation(r, message)
	}

	if message := move_engine.CheckMethodShape(
		p,
		entries,
		destination,
	); message != "" {
		return commit.FailValidation(r, message)
	}

	if message := move_engine.CheckTargetCollision(
		entries,
		destination,
	); message != "" {
		return commit.FailValidation(r, message)
	}

	if message := s.checkMovedInterfaces(
		v,
		directory,
		all,
		entries,
		move_engine.QualifiedType(source),
	); message != "" {
		return commit.FailValidation(r, message)
	}

	holders, message := move_engine.RouteCallers(
		all,
		set,
		p,
		source,
		destination,
		entries,
	)

	if message != "" {
		return commit.FailValidation(r, message)
	}

	plan := relocation.NewPlan()
	plan.Set = set
	plan.All = all
	plan.Source = p
	plan.Target = target
	plan.Entries = entries
	plan.Holders = holders
	plan.PackagePath = packagePath
	plan.TargetPackagePath = targetPackagePath

	if message := move_engine.Prepare(plan, receivers); message != "" {
		return commit.FailValidation(r, message)
	}

	for i := range receivers {
		plan.Renames[i] = targetType
	}

	for _, entry := range entries {
		out.Resymbol(
			filepath.Dir(set.Position(entry.File.Pos()).Filename),
			identifier.MemberName(typeName, entry.Symbol),
			plan.MoveDirectory,
			identifier.MemberName(targetType, entry.Symbol),
		)
	}

	return move_engine.Finish(r, plan, out)
}
