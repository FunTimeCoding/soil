package choice_set

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Set struct {
	Identifier int64
	Name       string
	Choices    []string
	Raw        *netbox.CustomFieldChoiceSet
}
