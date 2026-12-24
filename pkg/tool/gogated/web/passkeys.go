package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/web/passkey_page"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) passkeys(
	w http.ResponseWriter,
	r *http.Request,
) {
	rows, e := s.service.UserPasskeys(r.Context(), guard.Subject(r))
	errors.Panic(e)
	content := []gomponents.Node{
		html.H1(gomponents.Textf("Passkeys (%d)", len(rows))),
		passkey_page.Table(rows),
	}
	content = append(content, passkey_page.AddForm()...)
	s.view.RenderPage(
		w,
		constant.PasskeysTitle,
		constant.PasskeysPath,
		content...,
	)
}
