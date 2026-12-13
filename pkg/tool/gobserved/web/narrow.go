package web

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/alertmanager/pkg/labels"
	"maps"
	"slices"
)

func narrow(l map[string]string) (labels.Matchers, error) {
	var result labels.Matchers

	for _, k := range slices.Sorted(maps.Keys(l)) {
		if k == prometheusConstant.AlertnameLabel {
			continue
		}

		m, e := labels.NewMatcher(labels.MatchEqual, k, l[k])

		if e != nil {
			return nil, e
		}

		result = append(result, m)
	}

	return result, nil
}
