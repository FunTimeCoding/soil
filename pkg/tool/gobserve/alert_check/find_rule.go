package alert_check

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

func findRule(
	v []client.Rule,
	name string,
) *client.Rule {
	for i := range v {
		if v[i].Name == name {
			return &v[i]
		}
	}

	return nil
}
