package seed_daemon_tester

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/seed_watcher"
)

func Watchers(workers []face.Worker) []*seed_watcher.Watcher {
	var result []*seed_watcher.Watcher

	for _, w := range workers {
		if v, okay := w.(*seed_watcher.Watcher); okay {
			result = append(result, v)
		}
	}

	return result
}
