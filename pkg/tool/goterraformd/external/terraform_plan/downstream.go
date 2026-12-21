package terraform_plan

import "github.com/funtimecoding/soil/pkg/provision/types/change"

func Downstream(
	p *Plan,
	attribute map[string]string,
) *change.Change {
	return change.New(
		addresses(p),
		newHostIndex(p, attribute).events(p.ResourceChanges),
	)
}
