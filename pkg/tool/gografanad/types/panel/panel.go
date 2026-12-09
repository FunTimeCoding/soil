package panel

import "github.com/funtimecoding/soil/pkg/markup/ordered_map"

type Panel struct {
	Stat       string                 `yaml:"stat"`
	Table      string                 `yaml:"table"`
	Logs       string                 `yaml:"logs"`
	Query      string                 `yaml:"query"`
	Unit       string                 `yaml:"unit"`
	Thresholds map[string]float64     `yaml:"thresholds"`
	Columns    ordered_map.OrderedMap `yaml:"columns"`
}
