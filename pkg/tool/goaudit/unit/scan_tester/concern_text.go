package scan_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"strings"
)

func ConcernText(
	key string,
	s *scan.Service,
) string {
	var result []string

	for _, c := range s.Concerns {
		if c.Key == key {
			result = append(result, c.Text)
		}
	}

	return strings.Join(result, "\n")
}
