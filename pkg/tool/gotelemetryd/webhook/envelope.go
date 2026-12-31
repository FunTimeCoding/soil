package webhook

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/external/sentry_envelope"
	"io"
	"net/http"
)

func (s *Server) envelope(
	w http.ResponseWriter,
	q *http.Request,
) {
	defer func() {
		if v := recover(); v != nil {
			s.refuse(
				w,
				http.StatusInternalServerError,
				fmt.Errorf("panic: %v", v),
			)
		}
	}()
	body := http.MaxBytesReader(w, q.Body, constant.EnvelopeSize)
	defer errors.LogClose(body)
	b, e := io.ReadAll(body)

	if e != nil {
		s.refuse(w, http.StatusBadRequest, e)

		return
	}

	reports, f := sentry_envelope.Decode(b)

	if f != nil {
		s.refuse(w, http.StatusBadRequest, f)

		return
	}

	for _, r := range reports {
		if g := s.issue.Record(q.Context(), r); g != nil {
			s.refuse(w, http.StatusInternalServerError, g)

			return
		}
	}

	w.WriteHeader(http.StatusOK)
}
