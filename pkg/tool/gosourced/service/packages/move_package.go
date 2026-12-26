package packages

import (
	"context"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) MovePackage(
	x context.Context,
	directory string,
	packagePath string,
	targetPackagePath string,
	dryRun bool,
) (*output.Results, error) {
	return s.commit.Transact(
		x,
		directory,
		[]string{join.Empty(packagePath, goModConstant.RecursivePattern)},
		constant.CompilingTree,
		dryRun,
		func(
			v *view.View,
			d string,
			out *change_sink.Sink,
		) (*output.Results, error) {
			if d != directory {
				return s.movePackageFollow(
					v,
					d,
					packagePath,
					targetPackagePath,
					out,
				)
			}

			return s.movePackageBody(v, d, packagePath, targetPackagePath, out)
		},
	)
}
