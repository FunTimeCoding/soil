package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/symbol_rename"
)

func (s *Service) RenameSymbols(
	x context.Context,
	directory string,
	packagePath string,
	renames []*symbol_rename.Rename,
	dryRun bool,
) (*output.Results, error) {
	refused := output.NewResults(directory)

	if len(renames) == 0 {
		return commit.FailValidation(refused, "no renames given")
	}

	if message := duplicateTargets(renames); message != "" {
		return commit.FailValidation(refused, message)
	}

	return s.commit.Transact(
		x,
		directory,
		[]string{packagePath},
		constant.CompilingTree,
		dryRun,
		func(
			v *view.View,
			d string,
			out *change_sink.Sink,
		) (*output.Results, error) {
			return s.renameBody(v, d, packagePath, renames, out)
		},
	)
}
