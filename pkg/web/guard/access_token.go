package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/guard/access_token_key"
)

func AccessToken(x context.Context) string {
	token, _ := x.Value(access_token_key.Key{}).(string)

	return token
}
