package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
)

func ReadAll(r io.Reader) []byte {
	result, e := io.ReadAll(r)
	errors.Panic(e)

	return result
}
