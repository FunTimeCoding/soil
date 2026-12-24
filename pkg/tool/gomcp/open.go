package gomcp

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/model_context_configuration"
	"github.com/funtimecoding/soil/pkg/generative/model_context_session"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"os"
	"strings"
)

func open(
	x context.Context,
	o *option,
	target string,
) (*mcp.ClientSession, func(), error) {
	endpoint := target
	headers := map[string]string{}

	if !strings.Contains(target, constant.SchemeSeparator) {
		c, e := model_context_configuration.Read(o.directory)

		if e != nil {
			return nil, nil, e
		}

		s, f := model_context_configuration.Find(c, target, os.LookupEnv)

		if f != nil {
			return nil, nil, f
		}

		endpoint = s.Locator
		headers = s.Headers
	}

	if o.token != "" {
		headers[webConstant.AuthorizationHeader] = key_value.Space(
			webConstant.Bearer,
			o.token,
		)
	}

	p := stall_client.New().Headers(headers).Build()
	s, e := model_context_session.Open(
		x,
		constant.Identity.Name(),
		endpoint,
		p.StreamClient(),
	)

	if e != nil {
		p.Close()

		return nil, nil, e
	}

	return s, func() {
		errors.PanicClose(s)
		p.Close()
	}, nil
}
