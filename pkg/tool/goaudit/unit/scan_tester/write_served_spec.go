package scan_tester

import "testing/fstest"

func WriteServedSpec(
	v fstest.MapFS,
	spec string,
) {
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/server/server.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/generated/server/openapi.yaml"] = &fstest.MapFile{
		Data: []byte(spec),
	}
}
