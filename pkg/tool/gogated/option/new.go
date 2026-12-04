package option

import (
	"github.com/funtimecoding/soil/pkg/directory/face"
	"time"
)

func New() *Option {
	return &Option{
		Directory: func() face.DirectoryClient { return nil },
		Clock:     time.Now,
	}
}
