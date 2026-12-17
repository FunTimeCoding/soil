package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func CustomValue(x context.Context) {
	i := environment.Required(constant.JiraTestIssueEnvironment)
	f := environment.Required(constant.JiraTestFieldEnvironment)
	c := common.Jira().SetVerbose(true)
	defer c.Close()
	console.Format("Field value: %s\n", c.MustIssue(x, i).CustomValue(f))
}
