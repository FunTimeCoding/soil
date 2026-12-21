package terraform_plan

func newHostIndex(
	p *Plan,
	attribute map[string]string,
) *hostIndex {
	result := &hostIndex{
		resources: map[string]*Resource{},
		scope:     map[string]string{},
		calls:     map[string]*Call{},
		parents:   map[string]string{},
		outputs:   map[string]map[string]*Output{},
		values:    map[string][]map[string]any{},
		attribute: attribute,
	}

	if p.Configuration != nil && p.Configuration.RootModule != nil {
		result.addModule("", p.Configuration.RootModule)
	}

	if p.PriorState != nil && p.PriorState.Values != nil {
		result.addValues(p.PriorState.Values.RootModule)
	}

	if p.PlannedValues != nil {
		result.addValues(p.PlannedValues.RootModule)
	}

	return result
}
