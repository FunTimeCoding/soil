package option

import (
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/face"
)

func New() *Chrome {
	return &Chrome{
		Chromium: func() face.ChromiumClient {
			return chromium.NewEnvironment()
		},
	}
}
