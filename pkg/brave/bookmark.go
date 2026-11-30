package brave

import (
	"github.com/funtimecoding/soil/pkg/brave/bookmark"
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func Bookmark(
	settings string,
	profile string,
) (*bookmark.File, error) {
	p, e := Profile(settings, profile)

	if e != nil {
		return nil, e
	}

	b, f := system.ReadBytes(p.Path, constant.BookmarksFile)

	if f != nil {
		return nil, f
	}

	return bookmark.Parse(b)
}
