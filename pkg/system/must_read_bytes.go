package system

import "github.com/funtimecoding/soil/pkg/errors"

func MustReadBytes(
	base string,
	name string,
) []byte {
	result, e := ReadBytes(base, name)
	errors.Panic(e)

	return result
}
