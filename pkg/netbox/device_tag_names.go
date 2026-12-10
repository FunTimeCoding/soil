package netbox

import "context"

func (c *Client) DeviceTagNames(
	x context.Context,
	name string,
) ([]string, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	var result []string

	for _, t := range d.Raw.Tags {
		result = append(result, t.GetName())
	}

	return result, nil
}
