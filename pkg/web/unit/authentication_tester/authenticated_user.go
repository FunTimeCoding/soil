package authentication_tester

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (o *Tester) AuthenticatedUser() *signed_user.User {
	o.t.Helper()
	users := o.Party.Authenticated()

	if len(users) != 1 {
		o.t.Fatalf("expect one authenticated user, have %d", len(users))
	}

	return users[0]
}
