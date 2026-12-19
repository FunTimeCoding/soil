package token_check

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func rawMyself(
	x context.Context,
	host string,
	user string,
	token string,
) {
	rawGet(x, locator.New(host).Path("rest/api/2/myself").String(), user, token)
}
