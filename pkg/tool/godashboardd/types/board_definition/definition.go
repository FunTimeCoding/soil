package board_definition

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/upstream_connection"
)

type Definition struct {
	Connection upstream_connection.Connection `yaml:"connection"`
	Top        []*board_layout.Column         `yaml:"top"`
	Tail       board_layout.Tail              `yaml:"tail"`
}
