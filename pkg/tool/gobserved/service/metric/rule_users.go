package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

func ruleUsers(
	x context.Context,
	c face.PrometheusClient,
) (map[string][]*user.User, error) {
	rules, e := c.Rules()

	if e != nil {
		return nil, e
	}

	result := make(map[string][]*user.User)

	for _, r := range rules.Get() {
		kind := constant.RecordUser

		if r.IsAlert() {
			kind = constant.AlertUser
		}

		names, f := c.SelectedMetrics(x, r.Query)

		if f != nil {
			return nil, f
		}

		for _, n := range names {
			result[n] = append(result[n], user.New(kind, r.Name))
		}
	}

	return result, nil
}
