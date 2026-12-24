package known_users_fake

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (f *Fake) Record(_ context.Context, u *signed_user.User) error {
	f.Known[u.Subject] = u.Name

	return nil
}
