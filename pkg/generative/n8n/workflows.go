package n8n

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/n8n/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) Workflows(x context.Context) []*response.Workflow {
	var r *response.Workflows
	notation.MustDecode(c.Get(x, constant.N8nWorkflows), &r, false)

	return r.Payload
}
