package requester

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"golang.org/x/time/rate"
	"net/http"
	"time"
)

type Requester struct {
	base       *locator.Locator
	pool       *pool.Pool
	client     *http.Client
	userAgent  string
	header     map[string]string
	authorizer face.Authorizer
	refusal    func(
		int,
		[]byte,
	) error
	table   *refusal.Table
	reason  refusal.Reader
	subject string
	backoff time.Duration
	pace    *rate.Limiter
}
