package service_tester

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func WithEvents(stream string) Option {
	return func(o *Tester) {
		system.WriteFile(
			filepath.Join(o.capture, "events"),
			[]byte(stream),
			0644,
		)
	}
}
