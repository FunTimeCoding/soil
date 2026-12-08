package option

import (
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/face"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
)

func New() *Directory {
	return &Directory{
		Authorization: client.NewEnvironment,
		Source: func() face.DirectoryClient {
			return directory.NewEnvironment()
		},
	}
}
