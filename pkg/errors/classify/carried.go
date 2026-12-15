package classify

import (
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"slices"
)

func Carried(e error) string {
	if c := Class(e); slices.Contains(constant.CarriedClasses, c) {
		return c
	}

	return ""
}
