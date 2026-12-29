package user

import (
	"context"
	"other.test/lib"
)

func Serve(x context.Context) string {
	return lib.Log("serve")
}
