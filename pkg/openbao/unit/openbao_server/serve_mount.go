package openbao_server

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"net/http"
	"strings"
)

func (s *Server) serveMount(
	w http.ResponseWriter,
	r *http.Request,
	listing bool,
) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/mount/")

	if r.Method == http.MethodPut || r.Method == http.MethodPost {
		var body map[string]any
		notation.MustDecodeBytes(readBody(r), &body, false)
		s.written = body
	}

	switch {
	case r.Method == http.MethodDelete:
		s.deleted = append(s.deleted, path)
		w.WriteHeader(http.StatusNoContent)
	case path == "intermediate/generate/internal":
		answer(
			w,
			http.StatusOK,
			`{"data":{"csr":"alfa-request","key_id":"alfa-key"}}`,
		)
	case path == "intermediate/set-signed":
		answer(
			w,
			http.StatusOK,
			`{"data":{"imported_issuers":null,"mapping":{"alfa-issuer":"alfa-key"}}}`,
		)
	case listing && path == "issuers":
		answer(
			w,
			http.StatusOK,
			`{"data":{"keys":["bravo-issuer","alfa-issuer"]}}`,
		)
	case path == "issuer/alfa-issuer":
		answer(
			w,
			http.StatusOK,
			`{"data":{"key_id":"alfa-key","certificate":"alfa-certificate"}}`,
		)
	case path == "issuer/bravo-issuer":
		answer(
			w,
			http.StatusOK,
			`{"data":{"key_id":"","certificate":"bravo-certificate"}}`,
		)
	case path == "config/issuers":
		answer(w, http.StatusOK, `{"data":{"default":"bravo-issuer"}}`)
	default:
		answer(w, http.StatusNotFound, `{"errors":[]}`)
	}
}
