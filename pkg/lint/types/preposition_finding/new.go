package preposition_finding

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/token"
)

func New(
	name string,
	word string,
	kind constant.DeclarationKind,
	scope constant.CodeScope,
	detail string,
	exported bool,
	position token.Position,
) *Finding {
	return &Finding{
		Name:     name,
		Word:     word,
		Kind:     kind,
		Scope:    scope,
		Detail:   detail,
		Exported: exported,
		Path:     position.Filename,
		Line:     position.Line,
		Column:   position.Column,
	}
}
