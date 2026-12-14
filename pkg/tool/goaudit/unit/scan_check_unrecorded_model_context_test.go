package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
)

func TestUnrecordedModelContextFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.Surface(constant.FixtureUnrecordedSurface),
	)
	scan_tester.New(t).Concern(constant.UnrecordedModelContextKey, s)
}

func TestModelContextRecordingIntoMockFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.Surface(constant.FixtureMockRecordedSurface),
	)
	scan_tester.New(t).Concern(constant.UnrecordedModelContextKey, s)
}

func TestModelContextRecordingThroughParameterClean(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.Surface(constant.FixtureRecordedSurface),
	)
	scan_tester.New(t).NoConcern(constant.UnrecordedModelContextKey, s)
}

func TestRawModelContextServerNotAlsoUnrecorded(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Surface(constant.FixtureRawSurface))
	scan_tester.New(t).Concern(constant.RawModelContextServerKey, s)
	scan_tester.New(t).NoConcern(constant.UnrecordedModelContextKey, s)
}
