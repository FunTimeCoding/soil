package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
)

func ServeCertificateAsynchronous(
	s *http.Server,
	certificate string,
	key string,
) {
	go func() {
		errors.PanicServeFail(s.ListenAndServeTLS(certificate, key))
	}()
}
