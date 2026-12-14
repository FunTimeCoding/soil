package chart

import (
	"github.com/funtimecoding/soil/pkg/web/component/chart/series"
	"time"
)

type Chart struct {
	start      time.Time
	end        time.Time
	now        time.Time
	minimum    float64
	maximum    float64
	format     func(float64) string
	series     []*series.Series
	guide      bool
	projection bool
}
