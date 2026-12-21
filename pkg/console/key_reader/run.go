package key_reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/bubbletea"
	"github.com/funtimecoding/soil/pkg/console/key_reader/model"
)

func (r *Reader) Run(x context.Context) {
	bubbletea.Run(x, model.New(r))
}
