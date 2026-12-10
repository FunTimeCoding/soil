package panel

import "github.com/funtimecoding/soil/pkg/markup/ordered_map"

type Panel struct {
	Stat       string                 `yaml:"stat,omitempty"`
	Table      string                 `yaml:"table,omitempty"`
	Logs       string                 `yaml:"logs,omitempty"`
	Series     string                 `yaml:"series,omitempty"`
	Query      string                 `yaml:"query"`
	Legend     string                 `yaml:"legend,omitempty"`
	Width      string                 `yaml:"width,omitempty"`
	Unit       string                 `yaml:"unit,omitempty"`
	Thresholds map[string]float64     `yaml:"thresholds,omitempty"`
	Columns    ordered_map.OrderedMap `yaml:"columns,omitempty"`
}
