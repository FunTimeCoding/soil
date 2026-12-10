package grant

import "github.com/funtimecoding/soil/pkg/tool/goclauded/face"

type Grant struct {
	client  face.Client
	session string
	granted bool
	loaded  bool
	failure error
	asks    []string
}
