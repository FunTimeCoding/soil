package custom_field

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Field struct {
	Identifier  int64
	Name        string
	Label       string
	Kind        string
	ObjectTypes []string
	ChoiceSet   string
	Raw         *netbox.CustomField
}
