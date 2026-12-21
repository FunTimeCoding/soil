package top_stats_program

import (
	"context"
	"path/filepath"
)

func (p *Program) Import(
	x context.Context,
	template string,
	workdir string,
) error {
	return p.python(
		x,
		filepath.Join(p.path, "tiddler_import.py"),
		"--html",
		template,
		"--logfolder",
		workdir,
		"--download",
		workdir,
	)
}
