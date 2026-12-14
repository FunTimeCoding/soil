package mark

import (
	"context"
	"fmt"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context/example/mark/option"
	"github.com/funtimecoding/soil/pkg/generative/model_context/server"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/mark3labs/mcp-go/mcp"
	mark "github.com/mark3labs/mcp-go/server"
	"net/http"
	"os"
)

func Run(o *option.Mark) {
	s := mark.NewMCPServer(
		"Demo",
		soil.DefaultVersion,
		mark.WithToolCapabilities(false),
	)
	defer errors.PanicClose(s)
	s.AddTool(
		mcp.NewTool(
			constant.ModelContextGreetTool,
			mcp.WithDescription("Say hello to someone"),
			mcp.WithString(
				constant.ModelContextNameParameter,
				mcp.Required(),
				mcp.Description("Name of the person to greet"),
			),
		),
		func(
			_ context.Context,
			r mcp.CallToolRequest,
		) (*mcp.CallToolResult, error) {
			name, e := r.RequireString(constant.ModelContextNameParameter)

			if e != nil {
				return mcp.NewToolResultError(e.Error()), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Hello %s", name)), nil
		},
	)
	s.AddResource(
		mcp.NewResource(
			constant.MarkReadmeDocument,
			"Project README",
			mcp.WithResourceDescription("The project's README file"),
			mcp.WithMIMEType(webConstant.Markdown),
		),
		func(
			_ context.Context,
			_ mcp.ReadResourceRequest,
		) ([]mcp.ResourceContents, error) {
			content, e := os.ReadFile(soil.ReadmeFile)

			if e != nil {
				return nil, e
			}

			return []mcp.ResourceContents{
				mcp.TextResourceContents{
					URI:      constant.MarkReadmeDocument,
					MIMEType: webConstant.Markdown,
					Text:     string(content),
				},
			}, nil
		},
	)
	s.AddResourceTemplate(
		mcp.NewResourceTemplate(
			"user://{id}/profile",
			"User Profile",
			mcp.WithTemplateDescription("Returns user profile information"),
			mcp.WithTemplateMIMEType(webConstant.Object),
		),
		func(
			_ context.Context,
			r mcp.ReadResourceRequest,
		) ([]mcp.ResourceContents, error) {
			p, e := profile(parseLocator(r.Params.URI))

			if e != nil {
				return nil, e
			}

			return []mcp.ResourceContents{
				mcp.TextResourceContents{
					URI:      r.Params.URI,
					MIMEType: webConstant.Object,
					Text:     p,
				},
			}, nil
		},
	)

	if o.Local {
		server.New(s).ServeLocal()
		system.KillSignalBlock()
	} else {
		v := server.New(s)
		m := http.NewServeMux()
		v.Setup(guard.New(m, web.ServiceTokens()))
		h := web.Server(m, constant.ModelContextAddress)
		web.ServeAsynchronous(h)
		system.KillSignalBlock()
		web.GracefulShutdown(context.Background(), h, true)
	}
}
