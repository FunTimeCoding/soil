package unit

import (
	"bufio"
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	generative "github.com/funtimecoding/soil/pkg/generative/model_context/server"
	"github.com/funtimecoding/soil/pkg/generative/unit/model_context_tester"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/mark3labs/mcp-go/server"
	"io"
	"testing"
)

func TestModelContextServerLegacyProtocol(t *testing.T) {
	m := server.NewMCPServer("probe", soil.DefaultVersion)
	defer errors.PanicClose(m)
	s := server.NewStdioServer(m)
	s.SetContextFunc(generative.LegacyProtocol)
	inputReader, inputWriter := io.Pipe()
	defer errors.PanicClose(inputReader)
	outputReader, outputWriter := io.Pipe()
	defer errors.PanicClose(outputReader)
	defer errors.PanicClose(outputWriter)
	done := make(chan error)
	go func() {
		done <- s.Listen(context.Background(), inputReader, outputWriter)
	}()
	_, e := fmt.Fprintln(inputWriter, constant.ModernDiscoverRequest)
	assert.FatalOnError(t, e)
	line, e := bufio.NewReader(outputReader).ReadString('\n')
	assert.FatalOnError(t, e)
	var r model_context_tester.DiscoverResponse
	notation.MustDecode(line, &r, true)
	errors.PanicClose(inputWriter)
	assert.FatalOnError(t, <-done)
	assert.Strings(
		t,
		[]string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"},
		r.Result.SupportedVersions,
	)
}
