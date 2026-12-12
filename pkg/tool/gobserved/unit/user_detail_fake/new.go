package user_detail_fake

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func New(u *signed_user.User) *Fake {
	return &Fake{User: u}
}
