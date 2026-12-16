package identity_server

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func answer(
	w http.ResponseWriter,
	status int,
	body any,
) {
	w.Header().Set(webConstant.ContentTypeHeader, webConstant.Object)
	w.WriteHeader(status)
	errors.PanicOnError(json.NewEncoder(w).Encode(body))
}
