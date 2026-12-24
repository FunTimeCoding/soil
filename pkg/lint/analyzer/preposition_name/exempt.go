package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/face"
	"go/types"
)

func exempt(
	o types.Object,
	faces *face.Set,
) bool {
	if faces.Implements(o) || option(o) {
		return true
	}

	switch v := o.(type) {
	case *types.Var:
		return !v.IsField() && !packageLevel(v) && bare(v.Name())
	case *types.Const:
		return !packageLevel(v) && bare(v.Name())
	}

	return false
}
