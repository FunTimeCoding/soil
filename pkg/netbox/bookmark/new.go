package bookmark

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(b *netbox.Bookmark) *Bookmark {
	return &Bookmark{
		Identifier:       b.GetId(),
		Display:          b.GetDisplay(),
		ObjectType:       b.GetObjectType(),
		ObjectIdentifier: b.GetObjectId(),
		Link:             objectLink(b.GetObject()),
		Created:          b.GetCreated(),
		Raw:              b,
	}
}
