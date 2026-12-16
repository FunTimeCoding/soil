package graph_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
)

func (s *Server) serve(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	body, e := io.ReadAll(r.Body)
	errors.PanicOnError(e)
	s.lock.Lock()
	defer s.lock.Unlock()
	s.exchanges = append(
		s.exchanges,
		Exchange{
			Method:        r.Method,
			Path:          r.URL.Path,
			Query:         r.URL.Query(),
			Form:          r.PostForm,
			Body:          string(body),
			Authorization: r.Header.Get(webConstant.AuthorizationHeader),
		},
	)
	queue := s.answers[r.URL.Path]

	if len(queue) == 0 {
		w.WriteHeader(http.StatusNotFound)

		return
	}

	a := queue[0]

	if len(queue) > 1 {
		s.answers[r.URL.Path] = queue[1:]
	}

	w.Header().Set(webConstant.ContentTypeHeader, webConstant.Object)
	w.WriteHeader(a.Status)
	_, f := w.Write([]byte(a.Body))
	errors.PanicOnError(f)
}
