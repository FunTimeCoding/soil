package module

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) RenameModule(
	x context.Context,
	directory string,
	modulePath string,
	newModulePath string,
	force bool,
	dryRun bool,
) (*output.Results, error) {
	contract := constant.CompilingTree

	if force {
		contract = constant.IntermediateStep
	}

	return s.commit.Transact(
		x,
		directory,
		nil,
		contract,
		dryRun,
		func(
			v *view.View,
			d string,
			out *change_sink.Sink,
		) (*output.Results, error) {
			return renameModuleBody(
				v,
				d,
				modulePath,
				newModulePath,
				force,
				dryRun,
				out,
			)
		},
	)
}
