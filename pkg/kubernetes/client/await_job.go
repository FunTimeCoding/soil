package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors/job"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"time"
)

func (c *Client) AwaitJob(
	x context.Context,
	namespace string,
	name string,
	limit time.Duration,
) error {
	start := time.Now()

	for {
		if limit > 0 && time.Since(start) > limit {
			return timeout.Format("job timeout: %s", name)
		}

		j, e := c.Job(x, namespace, name)

		if not_found.Is(e) {
			return nil
		}

		if e != nil {
			return e
		}

		if j.Raw.Status.CompletionTime != nil {
			console.Format("job done: %s\n", name)

			return nil
		}

		if j.Raw.Status.Failed > 0 {
			failure := job.New(name, "kubernetes", j.FailureCause())
			failure.Detail = map[string]any{"namespace": namespace}

			return failure
		}

		console.Format("job running: %s\n", name)
		time.Sleep(10 * time.Second)
	}
}
