package symbol_locator

import (
	"go/ast"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func FindSyntaxFile(
	fileSet *token.FileSet,
	p *packages.Package,
	filename string,
) *ast.File {
	for _, file := range p.Syntax {
		if fileSet.Position(file.Pos()).Filename == filename {
			return file
		}
	}

	return nil
}
