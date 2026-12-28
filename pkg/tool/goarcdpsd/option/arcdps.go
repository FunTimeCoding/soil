package option

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Arcdps struct {
	Metric   option.Web
	LogPath  string
	Interval time.Duration
	Clock    func() time.Time
	Raid     func() face.Client
}
