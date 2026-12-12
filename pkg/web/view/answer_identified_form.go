package view

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/form"
	"net/http"
	"net/url"
)

func (v *View) AnswerIdentifiedForm(
	w http.ResponseWriter,
	q *http.Request,
	r face.Reporter,
	e error,
	path string,
	identifier string,
	values url.Values,
) {
	if classify.Reportable(e) {
		v.Answer(w, q, r, e)

		return
	}

	form.IdentifierRedirect(w, q, path, identifier, e.Error(), values)
}
