package client

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/url"
)

func (c *Client) Require(next http.HandlerFunc) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		u := c.User(r)

		if u == nil {
			http.Redirect(
				w,
				r,
				join.Empty(
					c.signInPath,
					stringsConstant.Question,
					url.Values{
						constant.ReturnParameter: {r.URL.RequestURI()},
					}.Encode(),
				),
				http.StatusFound,
			)

			return
		}

		next(w, guard.WithUser(r, u))
	}
}
