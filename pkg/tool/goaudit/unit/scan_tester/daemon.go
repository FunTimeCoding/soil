package scan_tester

import "testing/fstest"

func Daemon(run string) fstest.MapFS {
	result := fstest.MapFS{}
	result["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	result["pkg/tool/gotestd/run.go"] = &fstest.MapFile{Data: []byte(run)}
	result["pkg/tool/gotestd/store/store.go"] = &fstest.MapFile{
		Data: []byte("package store\n"),
	}
	result["pkg/tool/gotestd/daemon/daemon.go"] = &fstest.MapFile{
		Data: []byte("package daemon\n\ntype Daemon struct{}\n"),
	}
	result["pkg/tool/gotestd/service/service.go"] = &fstest.MapFile{
		Data: []byte("package service\n\ntype Service struct{}\n"),
	}

	return result
}
