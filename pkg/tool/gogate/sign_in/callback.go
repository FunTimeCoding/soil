package sign_in

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	gogatedConstant "github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"sync"
)

func callback(
	state string,
	answers chan<- callbackAnswer,
) http.Handler {
	var once sync.Once

	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if r.URL.Path != webConstant.CallbackPath {
				http.NotFound(w, r)

				return
			}

			q := r.URL.Query()
			a := callbackAnswer{code: q.Get(gogatedConstant.ResponseCode)}

			switch {
			case q.Get(webConstant.ErrorParameter) != "":
				a.failure = validation.New(
					webConstant.AuthenticationRefusedFormat,
					q.Get(webConstant.ErrorParameter),
				)
			case q.Get(gogatedConstant.StateParameter) != state:
				a.failure = validation.New(
					webConstant.AuthenticationStateMismatch,
				)
			}

			once.Do(func() { answers <- a })

			if a.failure != nil {
				http.Error(w, a.failure.Error(), http.StatusBadRequest)

				return
			}

			web.WriteBytes(
				w,
				http.StatusOK,
				[]byte(webConstant.AuthenticatedPage),
			)
		},
	)
}
