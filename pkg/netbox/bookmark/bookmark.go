package bookmark

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"time"
)

type Bookmark struct {
	Identifier       int64
	Display          string
	ObjectType       string
	ObjectIdentifier int64
	Link             string
	Created          time.Time
	Raw              *netbox.Bookmark
}
