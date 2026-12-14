package store

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func marshalArguments(s oauth2.Arguments) string {
	return join.Space(s...)
}
