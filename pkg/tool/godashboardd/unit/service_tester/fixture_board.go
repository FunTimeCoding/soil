package service_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/board_tester"
)

func FixtureBoard() *board_definition.Definition {
	return board_tester.Read("board.yaml")
}
