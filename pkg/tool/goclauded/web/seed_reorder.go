package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"net/http"
	"strconv"
)

func (s *Server) seedReorder(
	w http.ResponseWriter,
	r *http.Request,
) {
	if e := r.ParseForm(); e != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)

		return
	}

	values := r.Form[constant.ItemParameter]
	var identifiers []uint

	for _, v := range values {
		n, e := strconv.ParseUint(v, 10, 64)

		if e != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)

			return
		}

		identifiers = append(identifiers, uint(n))
	}

	if e := s.seeds.Reorder(r.Context(), identifiers); e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
