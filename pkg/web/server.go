package web

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func Server(
	h http.Handler,
	address string,
) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           h,
		ReadHeaderTimeout: constant.RequestHeaderTimeout,
	}
}
