package authorization_tester

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"time"
)

func User() *signed_user.User {
	return signed_user.New(
		"kilo-subject",
		"Kilo Lima",
		"kilo.lima",
		"kilo.lima@example.test",
		time.Now().Add(time.Hour),
	)
}
