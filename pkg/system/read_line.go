package system

import (
	"bufio"
	"github.com/funtimecoding/soil/pkg/errors"
)

func ReadLine(r *bufio.Reader) string {
	result, e := r.ReadString('\n')
	errors.Panic(e)

	return result
}
