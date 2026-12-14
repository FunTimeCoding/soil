package scan_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"testing/fstest"
)

func RecordingDaemon(source string) fstest.MapFS {
	result := Daemon(constant.FixtureClosedRun)
	result["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureRecordedSurface),
	}
	result["pkg/tool/gotestd/daemon/new.go"] = &fstest.MapFile{
		Data: []byte(source),
	}

	return result
}
