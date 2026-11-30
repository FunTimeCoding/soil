package bidi_server

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"io"
	"net/http"
)

func (s *Server) switchWindow(
	w http.ResponseWriter,
	q *http.Request,
) {
	v := request.NewWindow("")
	b, e := io.ReadAll(q.Body)

	if e != nil || notation.DecodeBytes(b, v) != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	s.mutex.Lock()
	missing := v.Handle == s.missing
	s.window = v.Handle
	s.mutex.Unlock()

	if missing {
		w.WriteHeader(http.StatusNotFound)
		writer.Print(
			w,
			"%s",
			`{"value":{"error":"no such window","message":"Window not found"}}`,
		)

		return
	}

	writer.Print(w, "%s", `{"value":null}`)
}
