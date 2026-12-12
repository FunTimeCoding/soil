package internet_address_range

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.IPRange) *Range {
	s := v.GetStatus()

	return &Range{
		Identifier: v.GetId(),
		Start:      v.GetStartAddress(),
		End:        v.GetEndAddress(),
		Status:     string(s.GetValue()),
		Raw:        v,
	}
}
