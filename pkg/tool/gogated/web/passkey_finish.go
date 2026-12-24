package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
)

func (s *Server) passkeyFinish(
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, e := r.Cookie(constant.PasskeyEnrolmentCookie)

	if e != nil {
		http.Error(w, constant.PasskeyEnrolmentGone, http.StatusBadRequest)

		return
	}

	body := http.MaxBytesReader(w, r.Body, 1<<16)
	defer errors.PanicClose(body)
	_, f := s.service.FinishPasskeyEnrolment(
		r.Context(),
		guard.Subject(r),
		cookie.Value,
		r.URL.Query().Get(constant.PasskeyNameField),
		system.ReadAll(body),
	)

	switch {
	case validation.Is(f):
		http.Error(w, f.Error(), http.StatusBadRequest)

		return
	case f != nil:
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	http.SetCookie(
		w,
		&http.Cookie{
			Name:   constant.PasskeyEnrolmentCookie,
			MaxAge: -1,
			Path:   constant.PasskeysPath,
		},
	)
	w.WriteHeader(http.StatusNoContent)
}
