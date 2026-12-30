package mock_parser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func (p *Parser) WriteReport(
	_ context.Context,
	workdir string,
	_ string,
) error {
	p.calls++
	p.workdir = workdir

	if e := p.failures.Caller(); e != nil {
		return e
	}

	if p.report != "" {
		system.SaveFile(filepath.Join(workdir, "report.html"), p.report)
	}

	return nil
}
