package option

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	credentialFace "github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Ladybird struct {
	option.Web
	DownloadDirectory string
	ProfilePath       string
	PostgresLocator   string
	LitePath          string
	Headless          bool
	CleanDelay        time.Duration
	Client            func(events func(*message.Reply)) face.LadybirdClient
	Credential        func() credentialFace.Client
}
