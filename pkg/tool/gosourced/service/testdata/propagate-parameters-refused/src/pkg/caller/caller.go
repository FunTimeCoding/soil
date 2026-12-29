package caller

import (
	"context"
	"example/pkg/target"
)

type Namer interface {
	Name() string
}

type Named struct{}

var (
	_     Namer = Named{}
	reply       = Valued
	text        = target.Read("variable")
)

func init() {
	target.Read("init")
}

func (n Named) Name() string {
	return target.Read("name")
}

func Valued() string {
	return target.Read("value")
}

func Blank(_ context.Context) string {
	return target.Read("blank")
}

func Double(a context.Context, b context.Context) string {
	return target.Read("double")
}

func Numbered(x int) string {
	return target.Read("number")
}

func Shadowed(ctx context.Context) string {
	for _, ctx := range []string{"shadow"} {
		return target.Read(ctx)
	}

	return ""
}
