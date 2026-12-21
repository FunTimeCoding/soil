package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/instance"
)

func Connect(i *instance.Instance) (face.Connection, error) {
	return sqlite_connection.New(i.Path), nil
}
