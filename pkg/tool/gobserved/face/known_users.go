package face

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

type KnownUsers interface {
	Record(u *signed_user.User) error
	Names(subjects ...string) (map[string]string, error)
}
