package source_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
	"time"
)

func (o *Observer) tick(x context.Context) []error {
	started := time.Now()
	v, e := o.collect(x)

	if e != nil {
		v = []*outcome.Outcome{
			outcome.Failed(constant.IndexSource, time.Since(started), e),
		}
	}

	var result []error

	for _, u := range v {
		if f := o.record(u); f != nil {
			result = append(result, f)
		}
	}

	return result
}
