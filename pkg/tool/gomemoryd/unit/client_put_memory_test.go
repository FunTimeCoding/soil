package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/base"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"testing"
	"time"
)

func TestPutMemoryWithDescriptionOnly(t *testing.T) {
	s := base.New(t)
	o := save_option.New()
	o.Name = "pace"
	o.Content = "Original body."
	o.Description = "a test"
	identifier, e := s.Store().CreateMemory(t.Context(), o, time.Now())
	assert.NoError(t, e)
	c, f := client.NewClientWithResponses(
		s.ContextServer.Address(webConstant.RootPath),
		client.WithHTTPClient(s.ContextServer.Client()),
		client.WithRequestEditorFn(
			web.BearerEditor(generativeConstant.ModelContextTestToken),
		),
	)
	errors.Panic(f)
	r, g := c.PutMemoryWithResponse(
		context.Background(),
		identifier,
		client.PutMemoryJSONRequestBody{Description: new("a better test")},
	)
	assert.NoError(t, g)
	assert.Integer(t, http.StatusOK, r.StatusCode())
	m, h := s.Store().GetMemory(t.Context(), identifier)
	assert.NoError(t, h)
	assert.String(t, "pace", m.Name)
	assert.String(t, "Original body.", m.Content)
	assert.String(t, "a better test", m.Description)
}

func TestPutMemoryWithEmptyContentSetsIt(t *testing.T) {
	s := base.New(t)
	o := save_option.New()
	o.Name = "pace"
	o.Content = "Original body."
	o.Description = "a test"
	identifier, e := s.Store().CreateMemory(t.Context(), o, time.Now())
	assert.NoError(t, e)
	c, f := client.NewClientWithResponses(
		s.ContextServer.Address(webConstant.RootPath),
		client.WithHTTPClient(s.ContextServer.Client()),
		client.WithRequestEditorFn(
			web.BearerEditor(generativeConstant.ModelContextTestToken),
		),
	)
	errors.Panic(f)
	r, g := c.PutMemoryWithResponse(
		context.Background(),
		identifier,
		client.PutMemoryJSONRequestBody{Content: new("")},
	)
	assert.NoError(t, g)
	assert.Integer(t, http.StatusOK, r.StatusCode())
	m, h := s.Store().GetMemory(t.Context(), identifier)
	assert.NoError(t, h)
	assert.String(t, "pace", m.Name)
	assert.String(t, "", m.Content)
	assert.String(t, "a test", m.Description)
}
