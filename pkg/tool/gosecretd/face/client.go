package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
)

type Client interface {
	GetStatus(x context.Context) (*client.Status, error)
	ListSecrets(
		x context.Context,
		p *client.ListSecretsParams,
	) (*client.Listing, error)
	PutSecret(
		x context.Context,
		p *client.PutSecretParams,
		b client.PutSecretJSONRequestBody,
	) (*client.SecretKeys, error)
	RevealSecret(
		x context.Context,
		p *client.RevealSecretParams,
	) (*client.SecretValue, error)
	DeleteSecret(
		x context.Context,
		p *client.DeleteSecretParams,
	) (*client.SecretPath, error)
	DeleteSecretValue(
		x context.Context,
		p *client.DeleteSecretValueParams,
	) (*client.SecretKeys, error)
	ShowSecret(
		x context.Context,
		p *client.ShowSecretParams,
	) (*client.SecretKeys, error)
	CreateAuthorityKey(
		x context.Context,
		b client.CreateAuthorityKeyJSONRequestBody,
	) (*client.AuthorityKey, error)
	DeleteAuthorityKey(
		x context.Context,
		key string,
	) error
	PutAuthorityCertificate(
		x context.Context,
		b client.PutAuthorityCertificateJSONRequestBody,
	) (*client.AuthorityCertificateKey, error)
	ChooseAuthorityCertificate(
		x context.Context,
		b client.ChooseAuthorityCertificateJSONRequestBody,
	) error
	Address() string
	Reachable(x context.Context) error
	Close()
}
