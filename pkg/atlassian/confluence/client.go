package confluence

import "github.com/funtimecoding/soil/pkg/atlassian/confluence/basic"

type Client struct {
	host         string
	labels       []string
	basic        *basic.Client
	defaultSpace string
	defaultPage  string
	verbose      bool
}
