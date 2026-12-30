package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/issuer"
	"github.com/funtimecoding/soil/pkg/openbao/key_request"
	"github.com/funtimecoding/soil/pkg/openbao/status"
)

type OpenbaoClient interface {
	Health(x context.Context) (*status.Status, error)
	List(
		x context.Context,
		path string,
	) ([]string, error)
	Read(
		x context.Context,
		path string,
	) (map[string]string, error)
	Put(
		x context.Context,
		path string,
		values map[string]string,
	) error
	Delete(
		x context.Context,
		path string,
	) error
	GenerateRequest(
		x context.Context,
		mount string,
		commonName string,
	) (*key_request.Request, error)
	PutCertificate(
		x context.Context,
		mount string,
		certificate string,
	) (*issuer.Issuer, error)
	Issuers(
		x context.Context,
		mount string,
	) ([]*issuer.Issuer, error)
	DefaultIssuer(
		x context.Context,
		mount string,
	) (string, error)
	SetDefaultIssuer(
		x context.Context,
		mount string,
		identifier string,
	) error
	DeleteKey(
		x context.Context,
		mount string,
		identifier string,
	) error
	Reachable(x context.Context) error
	Address() string
	Close()
}
