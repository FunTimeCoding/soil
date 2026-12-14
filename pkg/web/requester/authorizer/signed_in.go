package authorizer

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/authorization/keychain_store"
	"github.com/funtimecoding/soil/pkg/web/authorization/trust"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
)

func signedIn(audience string) face.Authorizer {
	issuer := environment.Optional(constant.AuthorizationIssuerEnvironment)

	if issuer == "" {
		return nil
	}

	store := keychain_store.New(constant.SignInClient, constant.SignInClient)

	if _, found, e := store.FindToken(); e != nil || !found {
		return nil
	}

	directory, e := refresh_token.Directory()

	if e != nil {
		return nil
	}

	result := refresh_token.New(
		issuer,
		constant.SignInClient,
		audience,
		directory,
		store,
	)

	if roots := trust.Environment(); roots != nil {
		result.WithTrust(roots)
	}

	return result
}
