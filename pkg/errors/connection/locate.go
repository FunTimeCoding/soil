package connection

import (
	"errors"
	"net"
	"net/url"
)

func locate(e error) (string, string) {
	if request, okay := errors.AsType[*url.Error](e); okay {
		if u, f := url.Parse(request.URL); f == nil {
			return u.Host, u.Path
		}
	}

	var operation *net.OpError

	if errors.As(e, &operation) && operation.Addr != nil {
		return operation.Addr.String(), ""
	}

	return "", ""
}
