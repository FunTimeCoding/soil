package seed_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
)

func (w *Watcher) scan(y context.Context) {
	walked := w.walkDirectory(y)
	var files []discovered_file.File

	for _, f := range walked {
		files = append(
			files,
			discovered_file.File{
				Name:        f.Name,
				Path:        f.Path,
				ContentHash: f.ContentHash,
				Content:     f.Content,
				ModifyTime:  f.ModifyTime,
			},
		)
	}

	if e := w.sync(y, files); e != nil && classify.Reportable(e) {
		w.reporter.CaptureException(e)
	}
}
