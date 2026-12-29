package confluence

import (
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

type Client struct {
	host         string
	base         *locator.Locator
	labels       []string
	basic        *basic.Client
	defaultSpace string
	defaultPage  string
	verbose      bool
}
