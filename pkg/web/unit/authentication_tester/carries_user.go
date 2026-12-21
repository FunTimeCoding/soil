package authentication_tester

import "github.com/funtimecoding/soil/pkg/web/constant"

func (o *Tester) CarriesUser(r *Reply) bool {
	return cookie(r, constant.AuthorizationUserCookie) != nil
}
