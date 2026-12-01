package sublime

import (
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
)

type Client struct {
	base      *locator.Locator
	requester *requester.Requester
}
