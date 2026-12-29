package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
)

type ConcernClient interface {
	Report(x context.Context, address string) (*concern_report.Report, error)
	Close()
}
