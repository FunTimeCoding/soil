package gmail

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/callback"
	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
)

type Client struct {
	directory  string
	callback   *callback.Server
	credential *oauth2.Config
	service    *gmail.Service
}
