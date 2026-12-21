package terraform_plan

import provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"

func (x *hostIndex) ownHost(
	c *ResourceChange,
	a string,
) string {
	values := c.Change.New

	if a == provisionConstant.HostDelete {
		values = c.Change.Old
	}

	s, _ := values[x.attribute[c.Type]].(string)

	return s
}
