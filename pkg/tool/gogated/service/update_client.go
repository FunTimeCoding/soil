package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"slices"
	"strings"
)

func (s *Service) UpdateClient(
	x context.Context,
	identifier string,
	redirectLocators []string,
	scopes []string,
	grantTypes []string,
	responseTypes []string,
	tokenEndpointAuthMethod string,
	audiences []string,
) (*client.Client, error) {
	row, e := s.store.ClientRow(x, identifier)

	if e != nil {
		return nil, e
	}

	if len(redirectLocators) > 0 {
		row.RedirectLocators = strings.Join(redirectLocators, "\n")
	}

	if len(scopes) > 0 {
		row.Scopes = strings.Join(scopes, " ")
	}

	if len(grantTypes) > 0 {
		row.GrantTypes = strings.Join(grantTypes, " ")
	}

	if len(responseTypes) > 0 {
		row.ResponseTypes = strings.Join(responseTypes, " ")
	}

	if tokenEndpointAuthMethod != "" {
		row.TokenEndpointAuthMethod = tokenEndpointAuthMethod
	}

	if len(audiences) > 0 {
		row.Audiences = strings.Join(audiences, " ")
		grants := strings.Fields(row.GrantTypes)

		if !row.Public &&
			!slices.Contains(grants, constant.GrantClientCredentials) {
			row.GrantTypes = strings.Join(
				append(grants, constant.GrantClientCredentials),
				" ",
			)
		}
	}

	if e = s.store.UpdateClient(x, row); e != nil {
		return nil, e
	}

	return row, nil
}
