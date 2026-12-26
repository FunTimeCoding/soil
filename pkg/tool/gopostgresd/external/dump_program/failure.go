package dump_program

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/command"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"net"
	"strconv"
	"strings"
)

func failure(
	i *postgres_instance.Instance,
	e error,
) error {
	c, okay := errors.AsType[*command.CommandError](e)

	if !okay {
		return e
	}

	host := net.JoinHostPort(i.Host, strconv.Itoa(i.Port))
	said := func(markers ...string) bool {
		for _, m := range markers {
			if strings.Contains(c.Stderr, m) {
				return true
			}
		}

		return false
	}

	switch {
	case said(constant.DumpRefused):
		return connection.New(
			errorsConstant.Unreachable,
			host,
			"",
			errorsConstant.Refused,
		)
	case said(constant.DumpUnknownHost):
		return connection.New(
			errorsConstant.Unreachable,
			host,
			"",
			errorsConstant.UnknownHost,
		)
	case said(constant.DumpNoRoute, constant.DumpNoNetwork):
		return connection.New(
			errorsConstant.Unreachable,
			host,
			"",
			errorsConstant.NoRoute,
		)
	case said(constant.DumpExpired):
		return connection.New(
			errorsConstant.Timeout,
			host,
			"",
			errorsConstant.DeadlineExceeded,
		)
	case said(constant.DumpClosed, constant.DumpReset):
		return connection.New(
			errorsConstant.Dropped,
			host,
			"",
			errorsConstant.Broken,
		)
	default:
		return e
	}
}
