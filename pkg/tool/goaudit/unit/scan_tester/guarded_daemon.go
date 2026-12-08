package scan_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"testing/fstest"
)

func GuardedDaemon() fstest.MapFS {
	result := Daemon(constant.FixtureClosedRun)
	result["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}

	return result
}
