package pushover

import (
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
)

type Client struct {
	base      *locator.Locator
	user      string
	token     string
	priority  int
	requester *requester.Requester
}
