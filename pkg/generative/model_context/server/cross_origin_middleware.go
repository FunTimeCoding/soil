package server

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func crossOriginMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			w.Header().Set(
				webConstant.AllowedOriginHeader,
				webConstant.OriginAll,
			)
			w.Header().Set(
				webConstant.AllowedHeadersHeader,
				join.CommaSpace(
					[]string{
						webConstant.ContentTypeHeader,
						webConstant.AuthorizationHeader,
						webConstant.SessionIdentifierHeader,
						webConstant.ProtocolVersionHeader,
					},
				),
			)
			w.Header().Set(
				webConstant.AllowedMethodsHeader,
				join.CommaSpace(
					[]string{
						http.MethodGet,
						http.MethodPost,
						http.MethodDelete,
						http.MethodOptions,
					},
				),
			)
			w.Header().Set(
				webConstant.ExposedHeadersHeader,
				join.CommaSpace(
					[]string{
						webConstant.SessionIdentifierHeader,
						webConstant.ProtocolVersionHeader,
					},
				),
			)

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)

				return
			}

			next.ServeHTTP(w, r)
		},
	)
}
