package scan_tester

import "testing/fstest"

func StrictServer(source string) fstest.MapFS {
	result := fstest.MapFS{}
	result["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	result["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	result["pkg/tool/gotestd/generated/server/server.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	result["pkg/tool/gotestd/server/new.go"] = &fstest.MapFile{
		Data: []byte(source),
	}

	return result
}
