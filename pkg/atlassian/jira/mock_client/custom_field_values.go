package mock_client

import "github.com/funtimecoding/soil/pkg/atlassian/jira/custom_field_value"

func (c *Client) CustomFieldValues(
	_ string,
	_ string,
	_ string,
) ([]custom_field_value.Value, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return []custom_field_value.Value{}, nil
}
