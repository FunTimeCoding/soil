package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/monitor/collector"
	"github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/monitor/helper"
	"github.com/funtimecoding/soil/pkg/monitor/item"
	"github.com/funtimecoding/soil/pkg/monitor/item/source"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"testing"
)

func TestConstant(t *testing.T) {
	assert.Count(t, 3, soil.Severities)
	assert.Count(t, 4, soil.Statuses)
}

func TestItemConstant(t *testing.T) {
	assert.Count(t, 15, constant.Collectors)
}

func TestSource(t *testing.T) {
	assert.NotNil(t, source.New(0, 0, 0, 0, 0, helper.SeverityWeights(0, 0, 0)))
}

func TestItem(t *testing.T) {
	c := collector.New("example", "example", "examples", 0, nil)
	assert.String(
		t,
		"example-1",
		item.New(
			c,
			c.IntegerIdentifier(1),
			soil.Critical,
			stringsConstant.UpperAlfa,
			locator.New(webConstant.Example).Path("/1").String(),
			nil,
		).Identifier,
	)
}
