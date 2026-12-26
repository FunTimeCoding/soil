package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	mark "github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/identity"
	lifecycleConstant "github.com/funtimecoding/soil/pkg/lifecycle/constant"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/mark3labs/mcp-go/mcp"
	"testing"
	"time"
)

func TestSlowToolAnswersOnProtectedServer(t *testing.T) {
	for _, secure := range []bool{false, true} {
		t.Run(
			fmt.Sprintf("secure=%t", secure),
			func(t *testing.T) {
				m := mark.New(identity.Example(), memory.New()).Server()
				defer errors.PanicClose(m)
				m.AddTool(
					mcp.NewTool("slow"),
					func(
						context.Context,
						mcp.CallToolRequest,
					) (*mcp.CallToolResult, error) {
						time.Sleep(5 * lifecycleConstant.FixtureStreamLimit)

						return mcp.NewToolResultText("finished"), nil
					},
				)
				o := []model_context_server.Option{
					model_context_server.WithMiddleware(metric.New().Traffic),
					model_context_server.WithWriteTimeout(
						lifecycleConstant.FixtureStreamLimit,
					),
				}

				if secure {
					o = append(
						o,
						model_context_server.WithSecure(
							certificate_tester.New(t),
						),
					)
				}

				s := model_context_server.New(t, option.New(""), o...)
				s.Serve(func(g *guard.Mux) { server.New(m).Setup(g) })
				assert.String(
					t,
					"finished",
					s.Connect(t).MustCallTool("slow", nil),
				)
			},
		)
	}
}
