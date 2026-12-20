package board_layout

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout/dashboard_entry"

type Section struct {
	Name    string                   `yaml:"name"`
	Entries []*dashboard_entry.Entry `yaml:"entries"`
}
