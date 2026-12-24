package web

import (
	"fmt"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/url"
)

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		subject := s.authorization.Subject(r)

		if subject == "" {
			http.Redirect(
				w,
				r,
				fmt.Sprintf(
					"%s?return=%s",
					webConstant.LoginPath,
					url.QueryEscape(r.URL.Path),
				),
				http.StatusFound,
			)

			return
		}

		administrator, e := s.service.IsAdministrator(r.Context(), subject)

		if e != nil {
			s.view.Answer(w, r, s.reporter, e)

			return
		}

		if !administrator {
			http.Error(w, "forbidden", http.StatusForbidden)

			return
		}

		next(w, guard.WithSubject(r, subject))
	}
}
