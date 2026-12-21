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
		errors.Panic(e)

		return
	}

	b, f := io.ReadAll(r.Body)
	errors.Panic(f)
	s.mutex.Lock()
	s.posted = append(s.posted, string(b))
	s.mutex.Unlock()
	_, g := w.Write([]byte(`{"silenceID":"posted"}`))
	errors.Panic(g)
}
