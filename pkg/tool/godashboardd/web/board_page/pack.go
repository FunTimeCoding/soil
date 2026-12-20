package board_page

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout"

func Pack(
	sections []*board_layout.Section,
	columns int,
) [][]*board_layout.Section {
	result := make([][]*board_layout.Section, columns)
	weights := make([]int, columns)

	for _, v := range sections {
		shortest := 0

		for i, w := range weights {
			if w < weights[shortest] {
				shortest = i
			}
		}

		result[shortest] = append(result[shortest], v)
		weights[shortest] += weight(v)
	}

	return result
}
