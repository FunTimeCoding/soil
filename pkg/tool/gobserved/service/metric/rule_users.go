package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

func ruleUsers(
	x context.Context,
	c face.PrometheusClient,
) (map[string][]*reader.Reader, error) {
	rules, e := c.Rules(x)

	if e != nil {
		return nil, e
	}

	result := make(map[string][]*reader.Reader)

	for _, r := range rules.Get() {
		kind := constant.RecordUser

		if r.IsAlert() {
			kind = constant.AlertUser
		}

		selectors, f := c.Selectors(x, r.Query)

		if f != nil {
			return nil, f
		}

		u := user.New(kind, r.Name)

		for _, s := range selectors {
			result[s.Name] = append(result[s.Name], reader.New(u, s))
		}
	}

	return result, nil
}
