package network

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/integers"
	"net"
)

func SplitHostPort(s string) (string, int) {
	host, port, e := net.SplitHostPort(s)
	errors.Panic(e)

	return host, integers.MustParse(port)
}
