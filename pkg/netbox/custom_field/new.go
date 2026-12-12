package custom_field

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.CustomField) *Field {
	result := &Field{
		Identifier:  v.Id,
		Name:        v.Name,
		Label:       v.GetLabel(),
		ObjectTypes: v.ObjectTypes,
		Raw:         v,
	}

	if v.Type.Value != nil {
		result.Kind = string(*v.Type.Value)
	}

	if s := v.ChoiceSet.Get(); s != nil {
		result.ChoiceSet = s.Name
	}

	return result
}
