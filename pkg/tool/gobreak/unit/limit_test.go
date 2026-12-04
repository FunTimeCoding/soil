package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/test_event"
	testEventConstant "github.com/funtimecoding/soil/pkg/test_event/constant"
	"github.com/funtimecoding/soil/pkg/test_event/test_run"
	"github.com/funtimecoding/soil/pkg/tool/gobreak"
	"testing"
)

func TestLimitTenTimesLongestPackage(t *testing.T) {
	r := test_run.New(test_event.Parse(testEventConstant.FixtureTimeoutStream))
	assert.String(t, "13.12s", gobreak.Limit(r).String())
}

func TestLimitFloor(t *testing.T) {
	r := test_run.New(test_event.Parse(testEventConstant.FixtureMixedStream))
	assert.String(t, "10s", gobreak.Limit(r).String())
}
