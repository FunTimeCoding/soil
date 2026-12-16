package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"slices"
	"testing"
)

func TestCompareRecencyOrdersNewestFirst(t *testing.T) {
	v := []*alert.Alert{
		{Name: stringsConstant.UpperAlfa, Start: new(assert.NewDay(1))},
		{Name: stringsConstant.UpperBravo, Start: new(assert.NewDay(2))},
	}
	slices.SortStableFunc(v, alert.CompareRecency)
	assert.String(t, "Bravo", v[0].Name)
	assert.String(t, "Alfa", v[1].Name)
}

func TestCompareStartOrdersOldestFirst(t *testing.T) {
	v := []*alert.Alert{
		{Name: stringsConstant.UpperBravo, Start: new(assert.NewDay(2))},
		{Name: stringsConstant.UpperAlfa, Start: new(assert.NewDay(1))},
	}
	slices.SortStableFunc(v, alert.CompareStart)
	assert.String(t, "Alfa", v[0].Name)
	assert.String(t, "Bravo", v[1].Name)
}
