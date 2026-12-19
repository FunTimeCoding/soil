package query

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/query/filter"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func SumRate(
	name string,
	f *filter.Filter,
	minutes int,
	labels ...string,
) string {
	return fmt.Sprintf(
		"sum(%s) by (%s)",
		Rate(name, f, minutes),
		join.CommaSpace(labels),
	)
}
