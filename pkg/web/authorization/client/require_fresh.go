package client

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func (c *Client) RequireFresh(
	within time.Duration,
	next http.HandlerFunc,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		u := c.User(r)

		if u != nil && u.Fresh(within, time.Now()) {
			next(w, guard.WithUser(r, u))

			return
		}

		if r.Method != http.MethodGet {
			http.Error(
				w,
				constant.RecentAuthenticationRequired,
				http.StatusForbidden,
			)

			return
		}

		http.Redirect(
			w,
			r,
			join.Empty(
				c.loginPath,
				stringsConstant.Question,
				url.Values{
					constant.ReturnParameter: {r.URL.RequestURI()},
					constant.MaximumAgeParameter: {
						strconv.Itoa(int(within.Seconds())),
					},
				}.Encode(),
			),
			http.StatusFound,
		)
	}
}
