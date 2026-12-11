package mock_embed

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/types"
	"golang.org/x/tools/go/packages"
	"strings"
)

func isMock(
	p *packages.Package,
	t types.Type,
) bool {
	if pointer, okay := t.(*types.Pointer); okay {
		t = pointer.Elem()
	}

	named, okay := t.(*types.Named)

	if !okay {
		return false
	}

	o := named.Obj().Pkg()

	return o != nil && o != p.Types &&
		strings.HasPrefix(o.Name(), constant.MockPrefix)
}
