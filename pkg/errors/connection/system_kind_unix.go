//go:build unix

package connection

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"syscall"
)

func systemKind(e error) (string, string) {
	switch {
	case errors.Is(e, syscall.ECONNREFUSED):
		return constant.Unreachable, constant.Refused
	case errors.Is(e, syscall.EHOSTUNREACH),
		errors.Is(e, syscall.ENETUNREACH):

		return constant.Unreachable, constant.NoRoute
	case errors.Is(e, syscall.ENETDOWN):
		return constant.Unreachable, constant.NetworkOffline
	case errors.Is(e, syscall.ECONNRESET), errors.Is(e, syscall.EPIPE):
		return constant.Dropped, constant.Broken
	default:
		return "", ""
	}
}
