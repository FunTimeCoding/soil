package link

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func (l *Link) Failure(e error) error {
	if e == nil {
		return nil
	}

	if f := l.x.Err(); f != nil {
		return fmt.Errorf("%s: %w", constant.Subject, f)
	}

	return e
}
