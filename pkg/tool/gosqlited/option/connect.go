package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
)

func Connect(i *instance.Instance) (face.Connection, error) {
	return connection.New(i.Path), nil
}
