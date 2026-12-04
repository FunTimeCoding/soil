package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
)

type Reader struct {
	edges    []*edge.Edge
	section  constant.ReaderSection
	state    string
	declared *edge.Edge
}
