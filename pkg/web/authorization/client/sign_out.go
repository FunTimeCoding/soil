package client

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
)

func (c *Client) SignOut(
	w http.ResponseWriter,
	r *http.Request,
) {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:   constant.AuthorizationUserCookie,
			MaxAge: -1,
			Path:   constant.RootPath,
			Secure: c.secure,
		},
	)
	end, e := url.Parse(c.endSessionLocator(r.Context()))

	if e != nil || end.String() == "" {
		http.Redirect(w, r, constant.RootPath, http.StatusFound)

		return
	}

	q := end.Query()
	q.Set(constant.ClientIdentifierParameter, c.identifier)
	q.Set(constant.PostLogoutLocatorParameter, c.postLogoutLocator())
	end.RawQuery = q.Encode()
	http.Redirect(w, r, end.String(), http.StatusFound)
}
