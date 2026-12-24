package postgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/jackc/pgx/v5/pgxpool"
)

func (c *Client) open(x context.Context) (*pgxpool.Pool, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.closed {
		return nil, unexpected.Format("postgres client is closed")
	}

	if c.pool == nil {
		p, e := pgxpool.NewWithConfig(context.WithoutCancel(x), c.configuration)

		if e != nil {
			return nil, e
		}

		c.pool = p
	}

	return c.pool, nil
}
