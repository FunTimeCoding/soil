package grant

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
)

func New(
	x context.Context,
	client face.Client,
	session string,
) *Grant {
	return &Grant{caller: x, client: client, session: session}
}
