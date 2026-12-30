package openbao

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/key_request"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) GenerateRequest(
	x context.Context,
	mount string,
	commonName string,
) (*key_request.Request, error) {
	s, e := c.write(
		x,
		join.Slash([]string{mount, constant.GeneratePath}),
		map[string]any{
			constant.CommonNameField: commonName,
			constant.KeyTypeField:    constant.KeyType,
			constant.KeyBitField:     constant.KeyBit,
		},
	)

	if e != nil {
		return nil, e
	}

	return key_request.New(
		field(s, constant.RequestField),
		field(s, constant.KeyIdentifierField),
	), nil
}
