package relying_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"io"
	"net/http"
)

func subjectPage(
	w http.ResponseWriter,
	r *http.Request,
) {
	_, e := io.WriteString(w, guard.Subject(r))
	errors.PanicOnError(e)
}
