package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/client"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientAndItsMockKeepFace(t *testing.T) {
	r := client.New(locator.New("localhost").Insecure(), bearer.New("india"))
	m := mock_client.New(t)
	clients := []face.Client{r, m}

	for _, c := range clients {
		c.Close()
	}

	assert.Integer(t, 1, m.Closed)
}
