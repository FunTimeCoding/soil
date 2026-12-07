package service

import (
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"strings"
)

func (s *Service) RegisterMachineClient(
	name string,
	audiences []string,
) (*register_client.Response, error) {
	if name == "" {
		return nil, validation.New(constant.MachineNameRequired)
	}

	if len(audiences) == 0 {
		return nil, validation.New(constant.AudiencesRequired)
	}

	if s.store.ClientExists(name) {
		return nil, conflict.Format(constant.ClientTaken, name)
	}

	secret := uuid.New().String()
	hash, e := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)

	if e != nil {
		return nil, e
	}

	c := client.New(
		name,
		string(hash),
		"",
		constant.GrantClientCredentials,
		"",
		"",
		false,
		constant.AuthMethodClientSecretPost,
	)
	c.Audiences = strings.Join(audiences, " ")

	if f := s.store.CreateClient(c); f != nil {
		return nil, f
	}

	return register_client.NewResponse(name, secret, nil), nil
}
