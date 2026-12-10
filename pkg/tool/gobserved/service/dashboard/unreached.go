package dashboard

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"slices"
)

func unreached(e error) bool {
	return slices.Contains(
		[]string{
			errorsConstant.UnavailableClass,
			errorsConstant.UnreachableClass,
			errorsConstant.TimeoutClass,
			errorsConstant.DroppedClass,
		},
		classify.Class(e),
	)
}
