package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

func Connect(i *sqlite_instance.Instance) (face.Connection, error) {
	return sqlite_connection.New(i.Path), nil
}
