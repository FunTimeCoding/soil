package web

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func ClientAddress(r *http.Request) string {
	if s := r.Header.Get(constant.ForwardedAddressHeader); s != "" {
		return s
	}

	if s := r.Header.Get(constant.RealAddressHeader); s != "" {
		return s
	}

	return r.RemoteAddr
}
