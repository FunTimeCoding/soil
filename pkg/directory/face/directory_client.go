package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory/types/entry"
	"github.com/funtimecoding/soil/pkg/directory/types/search_record"
)

type DirectoryClient interface {
	Add(
		x context.Context,
		distinguishedName string,
		attributes map[string][]string,
	) error
	Authenticate(
		x context.Context,
		account string,
		password string,
	) (*entry.Entry, error)
	Base() string
	Delete(
		x context.Context,
		distinguishedName string,
	) error
	InGroup(
		x context.Context,
		account string,
	) (bool, error)
	Modify(
		x context.Context,
		distinguishedName string,
		attributes map[string][]string,
	) error
	Reachable(x context.Context) error
	Search(
		x context.Context,
		filter string,
		attributes []string,
	) ([]*search_record.Record, error)
	SetPassword(
		x context.Context,
		distinguishedName string,
		password string,
	) error
}
