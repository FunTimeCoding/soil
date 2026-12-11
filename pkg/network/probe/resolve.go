package probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/result"
	"slices"
	"strings"
	"time"
)

func (p *Probe) Resolve(
	x context.Context,
	name string,
	kind string,
	server string,
) (*result.Resolution, error) {
	kind = strings.ToUpper(kind)

	if !slices.Contains(constant.Kinds, kind) {
		return nil, validation.New(constant.KindUnknown, kind)
	}

	label := server

	if label == "" {
		label = constant.SystemResolver
	}

	answer := result.NewResolution(name, kind, label)
	bounded, cancel := context.WithTimeout(x, p.timeout)
	defer cancel()
	start := time.Now()
	records, e := lookup(bounded, resolver(server), kind, name)
	answer.Milliseconds = milliseconds(time.Since(start))

	if e != nil {
		answer.Failure = e.Error()

		return answer, nil
	}

	answer.Records = records

	return answer, nil
}
