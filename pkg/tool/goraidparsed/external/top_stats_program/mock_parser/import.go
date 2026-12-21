package mock_parser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func (p *Parser) Import(
	_ context.Context,
	template string,
	workdir string,
) error {
	p.calls++
	system.SaveFile(filepath.Join(workdir, filepath.Base(template)), "template")
	system.SaveFile(filepath.Join(workdir, "report.html"), "report")

	return nil
}
