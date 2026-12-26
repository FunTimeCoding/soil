package symbol

import (
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func checkMemberCollision(
	p *packages.Package,
	targetName string,
	receiver string,
) error {
	o := p.Types.Scope().Lookup(receiver)

	if o == nil {
		return nil
	}

	named, okay := o.Type().(*types.Named)

	if !okay {
		return nil
	}

	for method := range named.Methods() {
		if method.Name() == targetName {
			return conflict.Format(
				"method %s already exists on %s in %s",
				targetName,
				receiver,
				p.PkgPath,
			)
		}
	}

	if symbol_locator.StructField(named, targetName) != nil {
		return conflict.Format(
			"field %s already exists on %s in %s",
			targetName,
			receiver,
			p.PkgPath,
		)
	}

	return nil
}
