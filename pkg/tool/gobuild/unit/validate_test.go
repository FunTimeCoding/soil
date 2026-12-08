package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobuild"
	"github.com/funtimecoding/soil/pkg/tool/gobuild/option"
	"testing"
)

func TestValidateAcceptsNamesAndTargets(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed", "golint"}
	o.Targets = []string{"linux-amd64"}
	assert.FatalOnError(t, gobuild.Validate(o))
}

func TestValidateRefusesCommaList(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed,golint"}
	assert.Error(t, gobuild.Validate(o))
}

func TestValidateRefusesPathAsName(t *testing.T) {
	o := option.New()
	o.Names = []string{"cmd/gosed"}
	assert.Error(t, gobuild.Validate(o))
}

func TestValidateSplitsModuleAndVersion(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed"}
	o.Module = "github.com/funtimecoding/soil@v0.11.190"
	assert.FatalOnError(t, gobuild.Validate(o))
	assert.String(t, "github.com/funtimecoding/soil", o.Module)
	assert.String(t, "v0.11.190", o.Version)
}

func TestValidateLeavesModuleWithoutVersionToLatest(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed"}
	o.Module = "github.com/funtimecoding/soil"
	assert.FatalOnError(t, gobuild.Validate(o))
	assert.String(t, "", o.Version)
}

func TestValidateRefusesModuleWithoutNames(t *testing.T) {
	o := option.New()
	o.Module = "github.com/funtimecoding/soil"
	assert.Error(t, gobuild.Validate(o))
}

func TestValidateRefusesEmptyVersion(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed"}
	o.Module = "github.com/funtimecoding/soil@"
	assert.Error(t, gobuild.Validate(o))
}

func TestValidateRefusesMainWithModule(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed"}
	o.Module = "github.com/funtimecoding/soil"
	o.Main = "cmd/gosed/main.go"
	assert.Error(t, gobuild.Validate(o))
}

func TestValidateRefusesMainWithSeveralNames(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed", "golint"}
	o.Main = "cmd/gosed/main.go"
	assert.Error(t, gobuild.Validate(o))
}

func TestValidateRefusesOutputWithSeveralTargets(t *testing.T) {
	o := option.New()
	o.Names = []string{"gosed"}
	o.Targets = []string{"linux-amd64", "darwin-arm64"}
	o.Output = "tmp/gosed"
	assert.Error(t, gobuild.Validate(o))
}
