package discord_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/notation"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func answer(
	w http.ResponseWriter,
	status int,
	v any,
) {
	w.Header().Set(webConstant.ContentTypeHeader, webConstant.Object)
	w.WriteHeader(status)
	_, e := w.Write(notation.Marshal(v))
	errors.PanicOnError(e)
}
