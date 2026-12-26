package preposition_name

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/code_scope"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/types/preposition_finding"
	"go/ast"
	"golang.org/x/tools/go/packages"
	"strings"
)

func Findings(
	p *packages.Package,
	faces *face.Set,
) []*preposition_finding.Finding {
	var result []*preposition_finding.Finding
	q := qualifier(p.Types)

	for _, file := range p.Syntax {
		if ast.IsGenerated(file) {
			continue
		}

		name := p.Fset.Position(file.Pos()).Filename
		tests := testNames(file, strings.HasSuffix(name, soil.TestSuffix))
		tags := fieldTags(file)
		scope := code_scope.File(p, name)
		ast.Inspect(
			file,
			func(n ast.Node) bool {
				i, okay := n.(*ast.Ident)

				if !okay || tests[i] {
					return true
				}

				if f := find(p, faces, i, scope, q, tags[i]); f != nil {
					result = append(result, f)
				}

				return true
			},
		)
	}

	return result
}
