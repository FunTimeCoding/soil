package flow_tester

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (o *Tester) SignedInUser() *signed_user.User {
	o.t.Helper()
	users := o.relyingParty().SignedIn()

	if len(users) != 1 {
		o.t.Fatalf("expect one signed-in user, have %d", len(users))
	}

	return users[0]
}
