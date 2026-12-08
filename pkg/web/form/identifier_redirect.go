package form

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maps"
	"net/http"
	"net/url"
)

func IdentifierRedirect(
	w http.ResponseWriter,
	r *http.Request,
	path string,
	identifier string,
	message string,
	values url.Values,
) {
	carried := url.Values{constant.FormParameter: {identifier}}
	maps.Copy(carried, values)
	Redirect(w, r, path, message, carried)
}
