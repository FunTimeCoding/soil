package offer

import "github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"

type Offer struct {
	Host    string
	Entries []client.Entry
}
