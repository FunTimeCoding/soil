package panel

import (
	"github.com/funtimecoding/soil/pkg/markup/ordered_map"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/thresholds"
)

type Panel struct {
	Stat       string                 `yaml:"stat,omitempty"`
	Table      string                 `yaml:"table,omitempty"`
	Logs       string                 `yaml:"logs,omitempty"`
	Series     string                 `yaml:"series,omitempty"`
	Query      string                 `yaml:"query"`
	Legend     string                 `yaml:"legend,omitempty"`
	Width      string                 `yaml:"width,omitempty"`
	Unit       string                 `yaml:"unit,omitempty"`
	Thresholds thresholds.Thresholds  `yaml:"thresholds,omitempty"`
	Columns    ordered_map.OrderedMap `yaml:"columns,omitempty"`
}
