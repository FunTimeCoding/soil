package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
	"testing/fstest"
)

func TestDroppedRecorderFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.RecordingDaemon(constant.FixtureDroppedRecorder),
	)
	scan_tester.New(t).Concern(constant.DroppedRecorderKey, s)
}

func TestHandedRecorderClean(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.RecordingDaemon(constant.FixtureHandedRecorder),
	)
	scan_tester.New(t).NoConcern(constant.DroppedRecorderKey, s)
}

func TestRecorderHandedThroughBuildClean(t *testing.T) {
	v := scan_tester.RecordingDaemon(constant.FixtureForwardedRecorder)
	v["pkg/tool/gotestd/daemon/build.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureBuildHandsRecorder),
	}
	scan_tester.New(t).NoConcern(
		constant.DroppedRecorderKey,
		scan_tester.New(t).One(v),
	)
}

func TestRecorderForwardedWithoutHandOffFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.RecordingDaemon(constant.FixtureForwardedRecorder),
	)
	scan_tester.New(t).Concern(constant.DroppedRecorderKey, s)
}

func TestDaemonWithoutRecorderQuiet(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.RecordingDaemon(constant.FixtureRecorderlessDaemon),
	)
	scan_tester.New(t).NoConcern(constant.DroppedRecorderKey, s)
}

func TestMockRecorderInRunFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.Daemon(constant.FixtureMockRecorderRun),
	)
	scan_tester.New(t).Concern(constant.RunBuildsClientKey, s)
}

func TestRecorderDroppedBeforeServerFlagged(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.RestDaemon(constant.FixtureHandedRecorder),
	)
	scan_tester.New(t).Concern(constant.DroppedRecorderKey, s)
}

func TestRecorderHandedToBothSurfacesClean(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.RestDaemon(constant.FixtureHandsBothRecorder),
	)
	scan_tester.New(t).NoConcern(constant.DroppedRecorderKey, s)
}
