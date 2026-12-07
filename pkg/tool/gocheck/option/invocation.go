package option

import "github.com/funtimecoding/soil/pkg/tool/gosourced/face"

type Invocation struct {
	WorkDirectory string
	Home          string
	Session       string
	SourceDaemon  func() face.Client
	Root          string
	Reach         string
	Local         bool
	Summary       bool
}
