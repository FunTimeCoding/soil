package dashboard

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
)

func (s *Service) unreadable(
	dashboard string,
	e error,
) *unresolved.Unresolved {
	return unresolved.New(
		s.instance,
		dashboard,
		"",
		fmt.Sprintf("unreadable: %s", e),
	)
}
