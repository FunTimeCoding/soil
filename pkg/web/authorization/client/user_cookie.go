package client

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (c *Client) UserCookie(u *signed_user.User) *http.Cookie {
	b, e := json.Marshal(u)
	errors.PanicOnError(e)
	encrypted, e := c.encrypt(b)
	errors.PanicOnError(e)

	return &http.Cookie{
		Name:     constant.AuthorizationUserCookie,
		Value:    encrypted,
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteLaxMode,
		Path:     constant.RootPath,
		Expires:  u.Expiry,
	}
}
