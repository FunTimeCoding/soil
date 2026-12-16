package feed

import (
	"fmt"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (p *Page[T]) Link(
	path string,
	limit int,
) *string {
	if !p.More {
		return nil
	}

	return new(fmt.Sprintf(webConstant.NextLinkFormat, path, p.Next, limit))
}
