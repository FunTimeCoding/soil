package web

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/unsigned_integers"
	"net/http"
)

func queryIdentifier(r *http.Request) (uint, error) {
	v := r.URL.Query().Get(constant.Identifier)

	if result := unsigned_integers.ParseFallback(v, 0); result != 0 {
		return result, nil
	}

	return 0, validation.New("invalid entry: %q", v)
}
