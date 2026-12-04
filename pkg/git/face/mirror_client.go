package face

import "context"

type MirrorClient interface {
	Sync(x context.Context) error
	Fetch(x context.Context) error
	Export(
		commit string,
		target string,
	) (string, error)
	MergeBase(commit string) (string, error)
	Revision() string
}
