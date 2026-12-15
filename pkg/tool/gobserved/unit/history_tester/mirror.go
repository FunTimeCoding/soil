package history_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"testing"
	"time"
)

func Mirror(
	t *testing.T,
	c face.Client,
) *mock_client.Client {
	t.Helper()
	result := mock_client.New()
	limit := prometheusConstant.HistoryPageMaximum
	cursor := 0

	for {
		page, e := c.GetHistoryAfter(
			t.Context(),
			&client.GetHistoryAfterParams{Identifier: cursor, Limit: &limit},
		)
		assert.FatalOnError(t, e)

		for _, r := range page {
			start, f := time.Parse(time.RFC3339, r.Start)
			assert.FatalOnError(t, f)
			result.SeedHistory(r.Instance, r.Name, r.Labels, start)

			if r.End != nil {
				end, g := time.Parse(time.RFC3339, *r.End)
				assert.FatalOnError(t, g)
				result.ResolveHistory(r.Identifier, end)
			}

			cursor = r.Identifier
		}

		if len(page) < limit {
			return result
		}
	}
}
