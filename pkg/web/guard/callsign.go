package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/guard/callsign_key"
)

func callsign(x context.Context) string {
	c, _ := x.Value(callsign_key.Key{}).(string)

	return c
}
