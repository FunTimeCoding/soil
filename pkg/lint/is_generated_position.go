package lint

import (
	"github.com/funtimecoding/soil/pkg/source"
	"go/ast"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func IsGeneratedPosition(
	p *packages.Package,
	position token.Pos,
) bool {
	filename := p.Fset.Position(position).Filename

	for _, file := range p.Syntax {
		if p.Fset.File(file.Pos()).Name() == filename {
			return ast.IsGenerated(file)
		}
	}

	return source.IsGeneratedFile(filename)
}
