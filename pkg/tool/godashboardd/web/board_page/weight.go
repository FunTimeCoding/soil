package board_page

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout"

func weight(v *board_layout.Section) int {
	result := len(v.Entries)

	if v.Name != "" {
		result++
	}

	return result
}
