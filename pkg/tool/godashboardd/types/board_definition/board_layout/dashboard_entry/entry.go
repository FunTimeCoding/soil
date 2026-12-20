package dashboard_entry

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout/query_row"

type Entry struct {
	Label  string           `yaml:"label"`
	Link   string           `yaml:"link"`
	Icon   string           `yaml:"icon"`
	Widget string           `yaml:"widget"`
	Rows   []*query_row.Row `yaml:"rows"`
}
