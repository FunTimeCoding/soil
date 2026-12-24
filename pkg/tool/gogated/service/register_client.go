package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"strings"
)

func (s *Service) RegisterClient(
	x context.Context,
	r *register_client.Request,
) (*register_client.Response, error) {
	if len(r.RedirectLocators) == 0 && len(r.Audiences) == 0 {
		return nil, validation.New(constant.RedirectOrAudienceRequired)
	}

	if len(r.Audiences) > 0 && r.Name == "" {
		return nil, validation.New(constant.NameRequired)
	}

	clientIdentifier := r.Name

	if clientIdentifier == "" {
		clientIdentifier = uuid.New().String()
	} else {
		taken, e := s.store.ClientExists(x, clientIdentifier)

		if e != nil {
			return nil, e
		}

		if taken {
			return nil, conflict.Format(constant.ClientTaken, clientIdentifier)
		}
	}

	authMethod := r.TokenEndpointAuthMethod

	if authMethod == "" {
		authMethod = constant.AuthMethodClientSecretBasic
	}

	public := authMethod == constant.AuthMethodNone
	var secret string
	var hash []byte

	if !public {
		secret = uuid.New().String()
		h, e := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)

		if e != nil {
			return nil, e
		}

		hash = h
	}

	c := client.New(
		clientIdentifier,
		string(hash),
		strings.Join(r.RedirectLocators, "\n"),
		strings.Join(r.GrantTypes, " "),
		strings.Join(r.ResponseTypes, " "),
		strings.Join(r.Scopes, " "),
		public,
		authMethod,
	)
	c.Audiences = strings.Join(r.Audiences, " ")

	if f := s.store.CreateClient(x, c); f != nil {
		return nil, f
	}

	return register_client.NewResponse(
		clientIdentifier,
		secret,
		r.RedirectLocators,
	), nil
}
