package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
)

func (s *Server) passkeyBegin(
	w http.ResponseWriter,
	r *http.Request,
) {
	creation, enrolment, e := s.service.BeginPasskeyEnrolment(
		r.Context(),
		guard.Subject(r),
	)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	http.SetCookie(
		w,
		&http.Cookie{
			Name:     constant.PasskeyEnrolmentCookie,
			Value:    enrolment,
			Path:     constant.PasskeysPath,
			MaxAge:   int(constant.PasskeyEnrolmentLifetime.Seconds()),
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		},
	)
	web.EncodeNotation(w, creation)
}
