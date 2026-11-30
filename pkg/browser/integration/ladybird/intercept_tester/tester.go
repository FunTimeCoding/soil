package intercept_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"testing"
)

type Tester struct {
	Client    *ladybird.Client
	blocked   chan *response.RequestEvent
	intercept string
	t         *testing.T
}
