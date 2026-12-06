package known_user_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"time"
)

func (o *Tester) Record(
	subject string,
	name string,
) {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		o.Store().Record(
			signed_user.New(subject, name, "", "", time.Now().Add(time.Hour)),
		),
	)
}
