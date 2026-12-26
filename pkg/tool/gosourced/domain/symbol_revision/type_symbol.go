package symbol_revision

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_revision/qualifier"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/symbol"
	"go/ast"
	"go/token"
)

func typeSymbol(
	s *token.FileSet,
	f *ast.File,
	t *ast.TypeSpec,
	q *qualifier.Qualifier,
) *symbol.Symbol {
	position := s.Position(t.Pos())
	result := symbol.New(
		packageDirectory(s, f),
		f.Name.Name,
		"",
		t.Name.Name,
		constant.SymbolType,
		position.Filename,
		position.Line,
	)
	result.Start, result.End = span(s, t)
	q.Qualify(t, localNames(t))
	declaration := &ast.GenDecl{Tok: token.TYPE, Specs: []ast.Spec{t}}
	result.Body = render(s, declaration)
	result.Shape = anonymous(s, declaration, t.Name)

	return result
}
