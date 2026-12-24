package layout

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/palette"
)

func (p *Page) Commands(x context.Context) []*palette.Command {
	if !p.HasCommandPalette() {
		return nil
	}

	var result []*palette.Command

	if name := p.identity.Name(); name != "" {
		result = append(
			result,
			palette.NewCommand(
				name,
				constant.RootPath,
				constant.PaletteNavigate,
			),
		)
	}

	for _, i := range p.items {
		result = append(
			result,
			palette.NewCommand(i.Label(), i.Path(), constant.PaletteNavigate),
		)
	}

	if p.commands == nil {
		return result
	}

	return append(result, p.commands(x)...)
}
