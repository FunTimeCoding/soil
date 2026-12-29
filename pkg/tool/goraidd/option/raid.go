package option

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/face"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Raid struct {
	option.Web
	Metric          option.Web
	PostgresLocator string
	LitePath        string
	LogCachePath    string
	LogPath         string
	ElitePath       string
	OutputPath      string
	FirstRaidDay    time.Time
	Clock           func() time.Time
	Parser          func() face.Client
}
