package system_selection

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"

type Selection struct {
	Show    string
	Minimum score_minimum.Minimum
	Labels  map[string]string
	Search  string
}
