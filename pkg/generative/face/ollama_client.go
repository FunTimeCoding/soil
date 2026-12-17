package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama/chat_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/chat_response"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_response"
	"github.com/ollama/ollama/api"
)

type OllamaClient interface {
	Chat(x context.Context, v *chat_request.Request) (*chat_response.Response, error)
	ChatSimple(x context.Context, p string) *chat_response.Response
	MustChat(x context.Context, v *chat_request.Request) *chat_response.Response
	Generate(x context.Context, v *generate_request.Request) (*generate_response.Response, error)
	GenerateSimple(x context.Context, p string) *generate_response.Response
	GenerateFast(x context.Context, p string) *generate_response.Response
	GenerateNotation(x context.Context, p string) *generate_response.Response
	MustGenerate(x context.Context, v *generate_request.Request) *generate_response.Response
	GenerateStream(
		x context.Context,
		r *api.GenerateRequest,
		output chan<- string,
		response *api.GenerateResponse,
	) error
	MustGenerateStream(
		x context.Context,
		r *api.GenerateRequest,
		output chan<- string,
		response *api.GenerateResponse,
	)
	Embed(
		x context.Context,
		v []string,
	) ([][]float32, error)
	MustEmbed(
		x context.Context,
		v []string,
	) [][]float32
	EmbedSingle(
		x context.Context,
		v string,
	) ([]float32, error)
	MustEmbedSingle(
		x context.Context,
		v string,
	) []float32
	Embedding(
		x context.Context,
		model string,
		p string,
	) ([]float64, error)
	MustEmbedding(
		x context.Context,
		model string,
		p string,
	) []float64
	List(x context.Context) ([]api.ListModelResponse, error)
	MustList(x context.Context) []api.ListModelResponse
	Show(x context.Context, model string) (*api.ShowResponse, error)
	MustShow(x context.Context, model string) *api.ShowResponse
	Running(x context.Context) ([]api.ProcessModelResponse, error)
	MustRunning(x context.Context) []api.ProcessModelResponse
	Version(x context.Context) (string, error)
	MustVersion(x context.Context) string
	Reachable(x context.Context) error
	Locator() string
	Close()
}
