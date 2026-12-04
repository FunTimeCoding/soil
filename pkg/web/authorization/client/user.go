package client

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"time"
)

func (c *Client) User(r *http.Request) *signed_user.User {
	cookie, e := r.Cookie(constant.AuthorizationUserCookie)

	if e != nil {
		return nil
	}

	b, e := c.decrypt(cookie.Value)

	if e != nil {
		return nil
	}

	var result signed_user.User

	if json.Unmarshal(b, &result) != nil || result.Expired(time.Now()) {
		return nil
	}

	return &result
}
