package daemon

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogated/option"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func authorizationClient(o *option.Option) *client.Client {
	result := client.New(
		o.Issuer,
		o.AdminClientIdentifier,
		o.AdminClientSecret,
		webConstant.SignInPath,
		join.Empty(o.Issuer, webConstant.CallbackPath),
		client.DeriveKey(o.Secret),
	)

	if o.Trust != nil {
		result.WithTrust(o.Trust)
	}

	return result
}
