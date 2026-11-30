package brave

import (
	"github.com/funtimecoding/soil/pkg/brave/bookmark"
	"github.com/funtimecoding/soil/pkg/errors"
)

func MustBookmark(
	settings string,
	profile string,
) *bookmark.File {
	result, e := Bookmark(settings, profile)
	errors.PanicOnError(e)

	return result
}
