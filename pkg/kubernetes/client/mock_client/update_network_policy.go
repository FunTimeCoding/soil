package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"k8s.io/api/networking/v1"
)

func (c *Client) UpdateNetworkPolicy(
	x context.Context,
	p *v1.NetworkPolicy,
) error {
	if e := x.Err(); e != nil {
		return e
	}

	if c.Failure != nil {
		return c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	k := key(p.Namespace, p.Name)

	if _, okay := c.policies[k]; !okay {
		return not_found.New("network policy", k)
	}

	c.policies[k] = p.DeepCopy()

	return nil
}
