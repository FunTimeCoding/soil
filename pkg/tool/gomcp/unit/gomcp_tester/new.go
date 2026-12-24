package gomcp_tester

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	markServer "github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/mark3labs/mcp-go/mcp"
	"path/filepath"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	s := markServer.New(identity.Example(), memory.New()).Server()
	s.AddTool(
		mcp.NewTool(
			constant.FixtureAnsweringTool,
			mcp.WithString(constant.FixtureParameter),
		),
		func(
			_ context.Context,
			q mcp.CallToolRequest,
		) (*mcp.CallToolResult, error) {
			return response.Success(
				join.Empty(
					constant.FixtureAnswer,
					q.GetString(constant.FixtureParameter, ""),
				),
			)
		},
	)
	s.AddTool(
		mcp.NewTool(constant.FixtureFailingTool),
		func(
			context.Context,
			mcp.CallToolRequest,
		) (*mcp.CallToolResult, error) {
			return response.Fail(constant.FixtureRefusal)
		},
	)
	v := model_context_server.New(t, option.New(""))
	v.Serve(func(g *guard.Mux) { server.New(s).Setup(g) })
	t.Cleanup(v.Close)
	result := &Tester{t: t, Directory: t.TempDir()}
	system.SaveFile(
		filepath.Join(
			result.Directory,
			generativeConstant.ModelContextConfigurationFile,
		),
		fmt.Sprintf(
			constant.FixtureConfiguration,
			v.Address(webConstant.ModelContextPath),
			generativeConstant.ModelContextTestToken,
		),
	)

	return result
}
