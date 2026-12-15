package overview

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pending"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"time"
)

func pendingAlerts(rules []*rule.Rule) []*pending.Pending {
	var result []*pending.Pending

	for _, r := range rules {
		if r.RawAlert == nil || r.Severity == prometheusConstant.NoneSeverity ||
			time.Duration(r.Duration)*time.Second <
				constant.AlertPollInterval {
			continue
		}

		for _, a := range r.RawAlert.Alerts {
			if a.State == v1.AlertStatePending {
				result = append(result, pending.New(r, a))
			}
		}
	}

	return result
}
