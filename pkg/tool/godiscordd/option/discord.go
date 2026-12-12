package option

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Discord struct {
	option.Web
	Metric  option.Web
	Discord func() face.DiscordClient
}
