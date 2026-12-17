package ansible

import (
	"context"
	"github.com/apenella/go-ansible/v2/pkg/execute"
	"github.com/apenella/go-ansible/v2/pkg/playbook"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Execute(x context.Context, p *playbook.AnsiblePlaybookCmd) {
	errors.PanicOnError(
		execute.NewDefaultExecute(
			execute.WithCmd(p),
			execute.WithErrorEnrich(playbook.NewAnsiblePlaybookErrorEnrich()),
		).Execute(x),
	)
}
