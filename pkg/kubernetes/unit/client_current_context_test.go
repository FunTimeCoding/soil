package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/cluster_set"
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
		assert.NoError(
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
	assert.String(t, "alfa", cluster_set.New(path, []string{"alfa"}).Cluster())
}

func TestEnvironmentClientTakesCurrentContext(t *testing.T) {
	d := t.TempDir()
	path := filepath.Join(d, ".kube", "config")
	assert.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	assert.NoError(
		t,
		os.WriteFile(
			path,
			[]byte(fmt.Sprintf(constant.FixtureConfiguration, "bravo")),
			0o600,
		),
	)
	t.Setenv(soil.HomeEnvironment, d)
	t.Setenv("PATH", "")
	assert.String(t, "bravo", client.NewEnvironment().Cluster())
}
