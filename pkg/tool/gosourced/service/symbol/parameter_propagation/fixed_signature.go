package parameter_propagation

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"go/ast"
	"golang.org/x/tools/go/packages"
	"strings"
)

func (p *Propagation) fixedSignature(
	owner *packages.Package,
	file *ast.File,
	d *ast.FuncDecl,
) string {
	name := d.Name.Name

	switch {
	case !p.scope.Contains(owner.PkgPath):
		return "its package is outside the scope"
	case ast.IsGenerated(file):
		return "its file is generated"
	case d.Recv != nil:
		return ""
	case name == "init" || name == "main" && owner.Name == "main":
		return "the runtime calls it"
	case strings.HasSuffix(
		p.set.Position(file.Pos()).Filename,
		soil.TestSuffix,
	) && testEntry(name):

		return "the test runner calls it"
	}

	return ""
}
