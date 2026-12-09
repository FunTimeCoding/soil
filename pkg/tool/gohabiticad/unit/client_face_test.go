package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/client"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientAndItsMockShareFace(t *testing.T) {
	c := client.New(locator.New("gohabiticad.test"), bearer.New("token"))
	defer c.Close()
	m := mock_client.New(t)
	faces := []face.Client{c, m}
	assert.Count(t, 2, faces)
}
