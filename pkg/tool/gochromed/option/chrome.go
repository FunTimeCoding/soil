package option

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Chrome struct {
	option.Web
	Metric            option.Web
	DownloadDirectory string
	Chromium          func() face.ChromiumClient
}
