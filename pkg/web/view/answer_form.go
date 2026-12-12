package view

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/form"
	"net/http"
	"net/url"
)

func (v *View) AnswerForm(
	w http.ResponseWriter,
	q *http.Request,
	r face.Reporter,
	e error,
	path string,
	values url.Values,
) {
	if classify.Reportable(e) {
		v.Answer(w, q, r, e)

		return
	}

	form.Redirect(w, q, path, e.Error(), values)
}
