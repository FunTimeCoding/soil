package symbol

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"golang.org/x/tools/go/packages"
)

func widensInterface(
	all []*packages.Package,
	additions []*addition.Parameter,
) bool {
	for _, a := range additions {
		d, _, e := symbol_locator.FindDeclaration(
			all,
			a.PackagePath,
			a.Name,
			a.Receiver,
		)

		if e == nil && isInterfaceMethod(d) {
			return true
		}
	}

	return false
}
