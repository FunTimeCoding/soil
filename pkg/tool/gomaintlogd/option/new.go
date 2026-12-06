package option

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/option"
)

func New() *Log {
	return &Log{Web: option.Web{Authorization: client.OptionalEnvironment()}}
}
