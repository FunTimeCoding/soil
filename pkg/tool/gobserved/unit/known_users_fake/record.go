package known_users_fake

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (f *Fake) Record(u *signed_user.User) error {
	f.Known[u.Subject] = u.Name

	return nil
}
