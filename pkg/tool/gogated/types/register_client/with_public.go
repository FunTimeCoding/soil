package register_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"slices"
)

func (r *Request) WithPublic() *Request {
	r.TokenEndpointAuthMethod = constant.AuthMethodNone
	r.GrantTypes = slices.DeleteFunc(
		r.GrantTypes,
		func(grant string) bool {
			return grant == constant.GrantClientCredentials
		},
	)

	return r
}
