package scan_tester

import "testing/fstest"

func WriteClient(
	v fstest.MapFS,
	source string,
) {
	v["pkg/tool/gotestd/client/new.go"] = &fstest.MapFile{Data: []byte(source)}
}
