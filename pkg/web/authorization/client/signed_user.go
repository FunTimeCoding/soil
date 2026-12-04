package client

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/web/authorization/client/response"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func signedUser(
	verified *oidc.IDToken,
	now time.Time,
) (*signed_user.User, error) {
	var claims response.Claims

	if e := verified.Claims(&claims); e != nil {
		return nil, e
	}

	expiry := now.Add(constant.AuthorizationSessionCeiling)

	if verified.Expiry.Before(expiry) {
		expiry = verified.Expiry
	}

	return signed_user.New(
		verified.Subject,
		claims.Name,
		claims.PreferredUsername,
		claims.Email,
		expiry,
	), nil
}
