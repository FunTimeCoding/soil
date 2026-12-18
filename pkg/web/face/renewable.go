package face

import "context"

type Renewable interface {
	Authorizer
	Renew(x context.Context) error
}
