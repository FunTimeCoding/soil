package markup

import "github.com/funtimecoding/soil/pkg/errors"

func MustDecode(
	value string,
	structure any,
) {
	errors.Panic(Decode(value, structure))
}
