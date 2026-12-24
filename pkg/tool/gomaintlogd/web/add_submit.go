package web

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/web/entry_page"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/url"
)

func (s *Server) addSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(r.ParseForm())
	e := entry.Stub()
	e.Action = r.FormValue(constant.Action)
	e.Actor = *guard.Actor(r.Context(), r.FormValue(constant.Actor))
	e.System = r.FormValue(constant.System)
	e.Service = r.FormValue(constant.Service)
	e.Description = r.FormValue(constant.Description)
	f := s.service.Add(r.Context(), e)
	signed := guard.Subject(r) != ""

	if validation.Is(f) {
		s.view.RenderFragment(
			w,
			entry_page.AddForm(r.PostForm, f.Error(), signed),
		)

		return
	}

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	s.view.RenderStatusFragment(
		w,
		entry_page.AddForm(url.Values{}, "", signed),
		fmt.Sprintf("Entry added: %s by %s", e.Action, e.ActorName),
		webConstant.LayoutStatusSuccess,
	)
}
