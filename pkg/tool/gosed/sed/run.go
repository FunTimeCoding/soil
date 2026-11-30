package sed

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/gitlab"
	"github.com/funtimecoding/soil/pkg/strings/base64"
	"github.com/funtimecoding/soil/pkg/tool/common"
	"github.com/funtimecoding/soil/pkg/tool/gosed/sed/option"
)

func Run(o *option.Sed) error {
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

	if len(o.RawActions) > 0 {
		return runActions(x, c, p.Identifier, o)
	}

	f := c.MustFile(x, p.Identifier, o.Branch, o.Path)

	if f == nil {
		return fmt.Errorf("file does not exist: %s", o.Path)
	}

	c.MustCommit(
		x,
		p.Identifier,
		o.Branch,
		o.Message,
		o.Path,
		replaceLines(base64.Decode(f.Content), o.Replaces),
		true,
	)

	return nil
}
