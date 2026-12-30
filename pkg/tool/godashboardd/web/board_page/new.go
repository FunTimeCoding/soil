package board_page

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"

func New(b *board_definition.Definition) *Page {
	return &Page{board: b}
}
