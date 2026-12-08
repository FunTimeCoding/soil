package option

import "github.com/funtimecoding/soil/pkg/web/authorization/client"

func New() *Log {
	return &Log{Authorization: client.OptionalEnvironment()}
}
