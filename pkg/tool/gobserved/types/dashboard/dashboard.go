package dashboard

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel"

type Dashboard struct {
	Identifier string         `yaml:"-"`
	Title      string         `yaml:"title"`
	Home       bool           `yaml:"home,omitempty"`
	Panels     []*panel.Panel `yaml:"panels"`
}
