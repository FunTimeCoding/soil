package pushover

import "github.com/funtimecoding/soil/pkg/web/requester"

type Client struct {
	user      string
	token     string
	requester *requester.Requester
}
