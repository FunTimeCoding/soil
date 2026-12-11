package silence_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"net/http"
)

func (s *Server) serve(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		_, e := w.Write([]byte(s.silences))
		errors.PanicOnError(e)

		return
	}

	b, f := io.ReadAll(r.Body)
	errors.PanicOnError(f)
	s.mutex.Lock()
	s.posted = append(s.posted, string(b))
	s.mutex.Unlock()
	_, g := w.Write([]byte(`{"silenceID":"posted"}`))
	errors.PanicOnError(g)
}
