package user_detail_fake

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

type Fake struct {
	User    *signed_user.User
	Failure error
	Asked   []string
}
