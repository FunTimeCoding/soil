package user

import (
	"context"
	"other.test/lib"
)

func Text() string {
	return lib.High("text")
}

func Serve(x context.Context) string {
	return Text() + lib.Low("serve")
}
