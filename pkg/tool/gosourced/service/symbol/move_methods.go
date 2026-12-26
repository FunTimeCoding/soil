package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) MoveMethods(
	x context.Context,
	directory string,
	packagePath string,
	typeName string,
	methods []string,
	targetPackagePath string,
	targetType string,
	targetFile string,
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
				return s.moveMethodsFollow(v, d, packagePath, typeName, methods)
			}

			return s.moveMethodsBody(
				v,
				d,
				packagePath,
				typeName,
				methods,
				targetPackagePath,
				targetType,
				targetFile,
				out,
			)
		},
	)
}
