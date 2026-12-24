package environment

import "github.com/funtimecoding/soil/pkg/integers"

func RequiredInteger(name string) int {
	return integers.MustParse(Required(name))
}
