package choice_set

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.CustomFieldChoiceSet) *Set {
	result := &Set{
		Identifier: v.Id,
		Name:       v.Name,
		Choices:    []string{},
		Raw:        v,
	}

	for _, c := range v.ExtraChoices {
		if len(c) == 0 {
			continue
		}

		if value, okay := c[0].(string); okay {
			result.Choices = append(result.Choices, value)
		}
	}

	return result
}
