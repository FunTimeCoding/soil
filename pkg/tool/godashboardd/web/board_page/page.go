package board_page

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"

type Page struct {
	board  *board_definition.Definition
	values map[string][]string
}
