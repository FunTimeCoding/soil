package upstream_server

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"maps"
	"net/http"
)

func (s *Server) serve(
	w http.ResponseWriter,
	q *http.Request,
) {
	sent, f := io.ReadAll(q.Body)
	errors.Panic(f)
	kept := q.Clone(q.Context())
	kept.Body = io.NopCloser(bytes.NewReader(sent))
	s.mutex.Lock()
	s.requests = append(s.requests, kept)
	s.bodies = append(s.bodies, string(sent))
	status := s.statuses[min(len(s.requests), len(s.statuses))-1]
	var answer string

	if len(s.answers) > 0 {
		answer = s.answers[min(len(s.requests), len(s.answers))-1]
	}

	s.mutex.Unlock()

	if s.authorization != "" &&
		q.Header.Get(constant.AuthorizationHeader) != s.authorization {
		w.WriteHeader(http.StatusUnauthorized)

		return
	}

	maps.Copy(w.Header(), s.header)
	w.WriteHeader(status)

	if !bodyAllowed(status) {
		return
	}

	_, e := w.Write([]byte(answer))
	errors.Panic(e)
}
