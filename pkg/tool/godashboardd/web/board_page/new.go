package board_page

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"

func New(
	b *board_definition.Definition,
	values map[string][]string,
) *Page {
	return &Page{board: b, values: values}
}
