package lifecycle

import "github.com/funtimecoding/soil/pkg/system"

func (l *Lifecycle) Serve() {
	l.Run()
	system.KillSignalBlock()
	l.Close()
}
