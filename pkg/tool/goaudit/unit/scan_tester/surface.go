package scan_tester

import "testing/fstest"

func Surface(source string) fstest.MapFS {
	result := fstest.MapFS{}
	result["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	result["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	result["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte(source),
	}

	return result
}
