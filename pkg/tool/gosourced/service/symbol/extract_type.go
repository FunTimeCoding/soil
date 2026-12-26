package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) ExtractType(
	x context.Context,
	directory string,
	packagePath string,
	typeName string,
	targetPackagePath string,
	targetFile string,
	create bool,
	dryRun bool,
) (*output.Results, error) {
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
			if d != directory {
				return s.moveSymbolsFollow(
					v,
					d,
					packagePath,
					[]string{typeName},
					"",
					targetPackagePath,
					out,
				)
			}

			return s.extractTypeBody(
				v,
				d,
				packagePath,
				typeName,
				targetPackagePath,
				targetFile,
				create,
				out,
			)
		},
	)
}
