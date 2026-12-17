package record_query

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time/window"
)

type Selection struct {
	Criterion   constant.HistoryCriterion
	Name        string
	Identifiers []uint
	Window      *window.Window
}
