package module_callers

import "github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"

func (c *Callers) Declared() []string {
	var result []string

	for _, m := range named_type.Methods(c.Subject) {
		if c.Declares || m.Exported() {
			result = append(result, m.Name())
		}
	}

	return result
}
