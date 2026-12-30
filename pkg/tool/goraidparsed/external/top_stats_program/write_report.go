package top_stats_program

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/constant"
	"path/filepath"
)

func (p *Program) WriteReport(
	x context.Context,
	workdir string,
	template string,
) error {
	r := run.New().NoPanic()
	r.Directory = p.path
	r.Start(
		x,
		"python",
		filepath.Join(p.path, "tw5_top_stats.py"),
		"--input",
		workdir,
		"--config_file",
		filepath.Join(p.path, constant.ParserConfiguration),
		"--standalone-html",
		template,
	)

	return r.Error
}
