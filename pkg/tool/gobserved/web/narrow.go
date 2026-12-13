package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/prometheus/alertmanager/pkg/labels"
)

func narrow(l map[string]string) (labels.Matchers, error) {
	var result labels.Matchers

	for _, k := range constant.NarrowLabels {
		v := l[k]

		if v == "" {
			continue
		}

		m, e := labels.NewMatcher(labels.MatchEqual, k, v)

		if e != nil {
			return nil, e
		}

		result = append(result, m)
	}

	return result, nil
}
