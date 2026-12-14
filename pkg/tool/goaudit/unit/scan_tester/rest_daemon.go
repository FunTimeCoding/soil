package scan_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"testing/fstest"
)

func RestDaemon(source string) fstest.MapFS {
	result := RecordingDaemon(source)
	result["pkg/tool/gotestd/generated/server/server.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	result["pkg/tool/gotestd/server/new.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureRecordedServer),
	}

	return result
}
