package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/failure"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func (s *Server) answer(
	x context.Context,
	w http.ResponseWriter,
	e error,
) {
	result := failure.New(classify.Message(e, ""))

	if classify.Reportable(e) {
		result.EventIdentifier = s.reporter.Capture(x, e)
	}

	web.ObjectHeader(w)
	w.WriteHeader(classify.Answer(e).Status)
	web.Encode(w, result)
}
