package offer

import "github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"

func New(
	host string,
	entries []client.Entry,
) *Offer {
	return &Offer{Host: host, Entries: entries}
}
