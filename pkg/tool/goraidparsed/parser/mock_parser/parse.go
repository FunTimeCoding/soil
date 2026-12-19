package mock_parser

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"time"
)

func (p *Parser) Parse(
	_ context.Context,
	workdir string,
	_ time.Time,
) error {
	p.calls++
	p.workdir = workdir

	if p.failure != nil {
		return p.failure
	}

	for i := range p.tiddlers {
		system.SaveFile(
			filepath.Join(workdir, fmt.Sprintf("fight-%d.tid", i)),
			"tiddler",
		)
	}

	return nil
}
