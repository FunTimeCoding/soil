package layout

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/palette"
)

func (p *Page) WithCommands(
	commands func(context.Context) []*palette.Command,
) *Page {
	p.commands = commands

	return p
}
