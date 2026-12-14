package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
)

func TestStrictServerWithoutMiddlewareFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.StrictServer(constant.FixtureUnrecordedServer),
	)
	scan_tester.New(t).Concern(constant.StrictMiddlewareKey, s)
}

func TestStrictServerRecordingIntoMockFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.StrictServer(constant.FixtureMockRecordedServer),
	)
	scan_tester.New(t).Concern(constant.StrictMiddlewareKey, s)
}

func TestStrictServerRecordingThroughParameterClean(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.StrictServer(constant.FixtureRecordedServer),
	)
	scan_tester.New(t).NoConcern(constant.StrictMiddlewareKey, s)
	scan_tester.New(t).NoConcern(constant.UnbuiltStrictServerKey, s)
}

func TestStrictServerBuiltElsewhereFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.StrictServer(constant.FixtureUnbuiltServer),
	)
	scan_tester.New(t).Concern(constant.UnbuiltStrictServerKey, s)
	scan_tester.New(t).NoConcern(constant.StrictMiddlewareKey, s)
}

func TestServerWithoutGeneratedQuiet(t *testing.T) {
	v := scan_tester.StrictServer(constant.FixtureUnbuiltServer)
	delete(v, "pkg/tool/gotestd/generated/server/server.go")
	scan_tester.New(t).NoConcern(
		constant.UnbuiltStrictServerKey,
		scan_tester.New(t).One(v),
	)
}
