package overview

import "github.com/funtimecoding/soil/pkg/prometheus/rule"

func (o *Overview) RuleOf(fingerprint string) *rule.Rule {
	a, instance := o.FindAlert(fingerprint)

	if a == nil {
		return nil
	}

	for _, r := range o.Rules[instance] {
		if r.Name == a.Name && r.RawAlert != nil {
			return r
		}
	}

	return nil
}
