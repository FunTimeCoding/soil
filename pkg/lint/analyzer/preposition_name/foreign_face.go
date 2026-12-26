package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/face"
	"go/types"
)

func foreignFace(
	o types.Object,
	faces *face.Set,
	module string,
) bool {
	for _, i := range faces.Satisfied(o) {
		if !own(i.Package, module) {
			return true
		}
	}

	return false
}
