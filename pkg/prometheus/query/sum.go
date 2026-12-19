package query

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/query/filter"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func Sum(
	name string,
	f *filter.Filter,
	labels ...string,
) string {
	return fmt.Sprintf(
		"sum(%s) by (%s)",
		Filter(name, f),
		join.CommaSpace(labels),
	)
}
