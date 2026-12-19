package interface_list

import "github.com/funtimecoding/soil/pkg/netbox/network"

func (l List) Interface(name string) *network.Interface {
	for _, i := range l {
		if i.Name == name {
			return i
		}
	}

	return nil
}
