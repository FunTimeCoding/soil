package alert_processor

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/alert_filter"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/statistic"
	"slices"
)

func (p *Processor) Process(v []*alert.Alert) ([]*alert.Alert, *statistic.Statistic) {
	p.statistic.CountTotal(v)

	if p.enricher != nil {
		v = p.enricher.Run(v)
	}

	if p.changer != nil {
		v = p.changer.Run(v)
	}

	if p.nameFilter != nil {
		v = p.nameFilter.Run(v)
	}

	if p.labelFilter != nil {
		v = p.labelFilter.Run(v)
	}

	v = alert_filter.New(p.option).Run(v)

	for _, a := range v {
		a.Runbook = p.rule.Runbook(a.Name)
	}

	p.statistic.CountRelevant(v)
	result := slices.Clone(v)
	slices.SortStableFunc(result, alert.CompareRecency)

	return result, p.statistic
}
