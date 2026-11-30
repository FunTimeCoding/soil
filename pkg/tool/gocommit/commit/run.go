package commit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab"
	"github.com/funtimecoding/soil/pkg/strings"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/common"
	"github.com/funtimecoding/soil/pkg/tool/gocommit/commit/option"
)

func Run(o *option.Commit) error {
	if e := validate(o); e != nil {
		return e
	}

	c := gitlab.New(o.Host, o.Token)
	defer c.Close()
	x := context.Background()
	p, e := common.FindProject(x, c, o.Owner, o.Repository)

	if e != nil {
		return e
	}

	c.MustCommit(
		x,
		p.Identifier,
		o.Branch,
		o.Message,
		o.Path,
		strings.ReplaceAllSlice(
			system.MustReadFileUnsafe(o.Template),
			o.Replace,
		),
		c.MustFileExists(x, p, o.Branch, o.Path),
	)

	return nil
}
