package openbao

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/refusal"
	"slices"
)

func (c *Client) keys(
	x context.Context,
	path string,
) ([]string, error) {
	if e := c.authenticate(x); e != nil {
		return nil, e
	}

	s, e := c.client.Logical().ListWithContext(x, path)

	if e != nil {
		return nil, fmt.Errorf("list %s: %w", path, refusal.Classify(e))
	}

	result := []string{}

	if s == nil {
		return result, nil
	}

	found, _ := s.Data[constant.KeysField].([]any)

	for _, k := range found {
		result = append(result, fmt.Sprint(k))
	}

	slices.Sort(result)

	return result, nil
}
