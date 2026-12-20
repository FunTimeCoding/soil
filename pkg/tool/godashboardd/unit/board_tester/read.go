package board_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
)

func Read(name string) *board_definition.Definition {
	return board_definition.Parse(
		system.MustReadBytesUnsafe(
			fixture.Path(systemConstant.BoardPath, name),
		),
	)
}
