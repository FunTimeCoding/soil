package pattern

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func packageStructs(p *packages.Package) ([]string, []string) {
	scope := p.Types.Scope()
	var structs, receivers []string

	for _, name := range scope.Names() {
		t, okay := scope.Lookup(name).(*types.TypeName)

		if !okay || t.IsAlias() {
			continue
		}

		if file := symbol_locator.SyntaxFile(
			p,
			t.Pos(),
		); file != nil && ast.IsGenerated(file) {
			continue
		}

		named, structure := symbol_locator.NamedStruct(t)

		if structure == nil {
			continue
		}

		structs = append(structs, name)

		if named.NumMethods() > 0 {
			receivers = append(receivers, name)
		}
	}

	return structs, receivers
}
