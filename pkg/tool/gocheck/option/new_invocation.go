package option

import "github.com/funtimecoding/soil/pkg/tool/gosourced/face"

func NewInvocation(
	work string,
	home string,
	session string,
	daemon func() face.Client,
) *Invocation {
	return &Invocation{
		WorkDirectory: work,
		Home:          home,
		Session:       session,
		SourceDaemon:  daemon,
	}
}
