package terraform_plan

func addresses(p *Plan) []string {
	var result []string

	for _, c := range p.ResourceChanges {
		if action(c.Change.Actions) != "" {
			result = append(result, c.Address)
		}
	}

	return result
}
