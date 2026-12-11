package metric

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
)

func sourceUsers(
	x context.Context,
	c face.PrometheusClient,
	used []*usage.Usage,
	readers map[string][]*reader.Reader,
) []*unresolved.Unresolved {
	var result []*unresolved.Unresolved

	for _, u := range used {
		selectors, e := c.Selectors(x, u.Query)

		if e != nil {
			result = append(
				result,
				unresolved.New(
					u.User.Instance,
					u.User.Name,
					u.Panel,
					fmt.Sprintf("query does not parse: %s", e),
				),
			)

			continue
		}

		for _, s := range selectors {
			readers[s.Name] = append(readers[s.Name], reader.New(u.User, s))
		}
	}

	return result
}
