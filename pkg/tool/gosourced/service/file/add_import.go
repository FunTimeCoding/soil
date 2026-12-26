package file

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) AddImport(
	x context.Context,
	directory string,
	filePath string,
	importPath string,
	alias string,
	dryRun bool,
) (*output.Results, error) {
	return s.commit.Transact(
		x,
		directory,
		nil,
		constant.IntermediateStep,
		dryRun,
		func(
			_ *view.View,
			d string,
			out *change_sink.Sink,
		) (*output.Results, error) {
			return addImportBody(d, filePath, importPath, alias, out)
		},
	)
}
