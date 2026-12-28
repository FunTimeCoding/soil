package usage

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/module_path"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"go/types"
)

func model(
	t types.Type,
	module string,
) *types.Named {
	if t == nil {
		return nil
	}

	n := named_type.Named(t)

	if n == nil || !module_path.Contains(module, n.Obj().Pkg().Path()) {
		return nil
	}

	if _, okay := n.Underlying().(*types.Struct); !okay {
		return nil
	}

	return n
}
