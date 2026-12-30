package option

import (
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	vault "github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Certificate struct {
	option.Web
	Metric             option.Web
	PostgresLocator    string
	LitePath           string
	Project            string
	Branch             string
	AuthorityDirectory string
	SecretAuthority    string
	SecretPath         string
	Clock              func() time.Time
	Forge              func() face.GitLabClient
	Atlas              func() atlas.Client
	Vault              func() vault.Client
	VaultAuthority     string
}
