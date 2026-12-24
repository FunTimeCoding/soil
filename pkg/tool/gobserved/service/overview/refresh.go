package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"slices"
)

func (s *Service) Refresh(x context.Context) []error {
	result := overview.New()
	result.Read = true
	var errs []error

	for _, i := range s.instances {
		v, e := s.readAlertmanager(x, i, result)

		if e != nil {
			result.UnreachableInstances = append(result.UnreachableInstances, i)
			errs = append(errs, e)

			continue
		}

		if _, f := s.recorder.Observe(x, i, v, s.clock()); f != nil {
			errs = append(errs, f)
		}
	}

	for _, i := range s.ruling {
		v, e := s.metric.Rules(x, i)

		if e != nil {
			result.UnreachableRuleInstances = append(
				result.UnreachableRuleInstances,
				i,
			)
			errs = append(errs, e)

			continue
		}

		result.Rules[i] = v
		result.Pending = append(result.Pending, pendingAlerts(v)...)
	}

	sortAlerts(result.Alerts)
	sortPending(result.Pending)
	sortSilences(result.Silences)
	s.mutex.Lock()
	previous := s.current
	s.current = result
	s.lastRead = s.clock()
	s.mutex.Unlock()

	if !previous.Read ||
		!slices.Equal(
			previous.UnreachableInstances,
			result.UnreachableInstances,
		) ||
		!slices.Equal(
			previous.UnreachableRuleInstances,
			result.UnreachableRuleInstances,
		) ||
		!slices.EqualFunc(previous.Alerts, result.Alerts, sameAlert) ||
		!slices.EqualFunc(previous.Pending, result.Pending, samePending) ||
		!slices.EqualFunc(previous.Silences, result.Silences, sameSilence) {
		s.notifier.NotifyDebounced()
	}

	return errs
}
