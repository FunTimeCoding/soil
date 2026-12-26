package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/types/preposition_finding"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func find(
	p *packages.Package,
	faces *face.Set,
	ident *ast.Ident,
	scope constant.CodeScope,
	q types.Qualifier,
	tag string,
) *preposition_finding.Finding {
	o := p.TypesInfo.Defs[ident]

	if o == nil {
		return nil
	}

	word := spokenWord(o)

	if word == "" || exempt(o, faces, modulePath(p)) {
		return nil
	}

	return preposition_finding.New(
		ident.Name,
		word,
		declarationKind(o),
		scope,
		detail(o, q, tag),
		o.Exported(),
		p.Fset.Position(ident.Pos()),
	)
}
