package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"os"
	"path/filepath"
	"testing"
)

func TestClientTakesCurrentContextFromItsConfiguration(t *testing.T) {
	d := t.TempDir()
	path := filepath.Join(d, "config")
	other := filepath.Join(d, "other")

	for name, current := range map[string]string{path: "alfa", other: "bravo"} {
		assert.FatalOnError(
			t,
			os.WriteFile(
				name,
				[]byte(fmt.Sprintf(constant.FixtureConfiguration, current)),
				0o600,
			),
		)
	}

	t.Setenv("KUBECONFIG", other)
	t.Setenv("PATH", "")
	c := client.New(path, []string{"alfa"})
	assert.String(t, "alfa", c.Cluster())
}
