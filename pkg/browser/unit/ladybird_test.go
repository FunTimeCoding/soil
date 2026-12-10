package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/mock_client"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/unit/ladybird_tester"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/notation"
	"testing"
)

func TestLadybirdClientAndMockMatchFace(t *testing.T) {
	clients := []face.LadybirdClient{
		ladybird.New(ladybird_option.New()),
		mock_client.New(t),
	}
	assert.Count(t, 2, clients)
}

func TestLadybirdTreeDecodesContexts(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(
		constant.LadybirdTreeMethod,
		`{"contexts":[{"context":"c1","url":"about:blank","children":[]}]}`,
	)
	contexts, e := l.Client.Tree(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, contexts)
	assert.String(t, "c1", contexts[0].Identifier)
	assert.String(t, "about:blank", contexts[0].Locator)
	assert.String(t, "browsingContext.getTree", l.Server.Last().Method)
}

func TestLadybirdPreloadCarriesChannel(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdPreloadMethod, `{"script":"p1"}`)
	assert.FatalOnError(
		t,
		l.Client.AddPreloadScript(t.Context(), "(send) => {}", "alfa"),
	)
	r := l.Server.Last()
	assert.String(t, "script.addPreloadScript", r.Method)
	assert.String(
		t,
		`{"arguments":[{"type":"channel","value":{"channel":"alfa"}}],"functionDeclaration":"(send) => {}"}`,
		notation.Encode(r.Parameters, false),
	)
}

func TestLadybirdCreateTabInBackground(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdCreateMethod, `{"context":"c9"}`)
	context, e := l.Client.CreateTab(t.Context(), true)
	assert.FatalOnError(t, e)
	assert.String(t, "c9", context)
	assert.String(
		t,
		`{"background":true,"type":"tab"}`,
		notation.Encode(l.Server.Last().Parameters, false),
	)
}

func TestLadybirdCloseTabNamesContext(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdCloseMethod, `{}`)
	assert.FatalOnError(t, l.Client.CloseTab(t.Context(), "c9"))
	assert.String(t, "browsingContext.close", l.Server.Last().Method)
	assert.String(
		t,
		`{"context":"c9"}`,
		notation.Encode(l.Server.Last().Parameters, false),
	)
}

func TestLadybirdInterceptLimitedToTab(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdAddInterceptMethod, `{"intercept":"i1"}`)
	intercept, e := l.Client.AddIntercept(t.Context(), "c9")
	assert.FatalOnError(t, e)
	assert.String(t, "i1", intercept)
	assert.String(
		t,
		`{"contexts":["c9"],"phases":["beforeRequestSent"]}`,
		notation.Encode(l.Server.Last().Parameters, false),
	)
	l.Server.Answer(constant.LadybirdRemoveInterceptMethod, `{}`)
	assert.FatalOnError(t, l.Client.RemoveIntercept(t.Context(), "i1"))
	assert.String(
		t,
		`{"intercept":"i1"}`,
		notation.Encode(l.Server.Last().Parameters, false),
	)
}

func TestLadybirdProvideBlankAnswersRequest(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdProvideMethod, `{}`)
	assert.FatalOnError(t, l.Client.ProvideBlank(t.Context(), "r7"))
	assert.String(
		t,
		`{"body":{"type":"string","value":"<title>cleaning</title>"},"headers":[{"name":"Content-Type","value":{"type":"string","value":"text/html"}}],"reasonPhrase":"OK","request":"r7","statusCode":200}`,
		notation.Encode(l.Server.Last().Parameters, false),
	)
}

func TestLadybirdDeleteCookiesOnTab(t *testing.T) {
	l := ladybird_tester.New(t)
	assert.FatalOnError(t, l.Client.DeleteCookies(t.Context(), "c9"))
	assert.String(t, "c9", l.Server.Window())
	assert.Integer(t, 1, l.Server.Clearings())
}

func TestLadybirdDeleteCookiesMissingWindowNotFound(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.MissingWindow("gone")
	e := l.Client.DeleteCookies(t.Context(), "gone")
	assert.True(t, not_found.Is(e))
	assert.Integer(t, 0, l.Server.Clearings())
}

func TestLadybirdMissingFrameNotFound(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Refuse(
		constant.LadybirdNavigateMethod,
		constant.LadybirdNoSuchFrame,
		"Frame not found",
	)
	e := l.Client.Navigate(t.Context(), "c1", "https://example.com/")
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		"browsingContext.navigate: no such frame: Frame not found",
		e.Error(),
	)
}

func TestLadybirdInvalidArgumentValidation(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Refuse(
		constant.LadybirdNavigateMethod,
		constant.LadybirdInvalidArgument,
		"bad url",
	)
	assert.True(
		t,
		validation.Is(l.Client.Navigate(t.Context(), "c1", "not a locator")),
	)
}

func TestLadybirdFailedNavigationNotFound(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Refuse(
		constant.LadybirdNavigateMethod,
		constant.LadybirdUnknownError,
		constant.LadybirdNavigationFailed,
	)
	e := l.Client.Navigate(t.Context(), "c1", "https://host.invalid/")
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		"browsingContext.navigate: page not loaded: https://host.invalid/",
		e.Error(),
	)
}

func TestLadybirdUnknownErrorOutsideNavigationUnexpected(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Refuse(
		constant.LadybirdCaptureMethod,
		constant.LadybirdUnknownError,
		constant.LadybirdNavigationFailed,
	)
	_, e := l.Client.Screenshot(t.Context(), "c1")
	assert.True(t, unexpected.Is(e))
	assert.False(t, not_found.Is(e))
}

func TestLadybirdUnknownCommandUnexpected(t *testing.T) {
	_, e := ladybird_tester.New(t).Client.Screenshot(t.Context(), "c1")
	assert.True(t, unexpected.Is(e))
	assert.False(t, not_found.Is(e))
}

func TestLadybirdScriptExceptionValidation(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(
		constant.LadybirdEvaluateMethod,
		`{"type":"exception","exceptionDetails":{"text":"ReferenceError: x"}}`,
	)
	_, e := l.Client.Evaluate(t.Context(), "c1", "x")
	assert.True(t, validation.Is(e))
	assert.String(t, "script exception: ReferenceError: x", e.Error())
}

func TestLadybirdEvaluateReturnsResult(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(
		constant.LadybirdEvaluateMethod,
		`{"type":"success","result":{"type":"number","value":3}}`,
	)
	result, e := l.Client.Evaluate(t.Context(), "c1", "1+2")
	assert.FatalOnError(t, e)
	assert.String(t, `{"type":"number","value":3}`, string(result))
}

func TestLadybirdScreenshotDecodesImage(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdCaptureMethod, `{"data":"cG5n"}`)
	image, e := l.Client.Screenshot(t.Context(), "c1")
	assert.FatalOnError(t, e)
	assert.String(t, "png", string(image))
}

func TestLadybirdEventReachesCallback(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdSubscribeMethod, `{}`)
	assert.FatalOnError(t, l.Client.Subscribe(t.Context(), "log.entryAdded"))
	l.Server.Emit("log.entryAdded", `{"level":"info","text":"hello"}`)
	r := l.Event()
	assert.String(t, "log.entryAdded", r.Method)
	assert.String(t, `{"level":"info","text":"hello"}`, string(r.Parameters))
}

func TestLadybirdCloseDeletesSession(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Client.Close()
	assert.True(t, l.Server.Deleted())
}

func TestLadybirdCloseSurvivesStoppedDriver(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Stop()
	l.Client.Close()
	assert.False(t, l.Server.Deleted())
}

func TestCancelledCallerNeverReachesLadybird(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdTreeMethod, `{"contexts":[]}`)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := l.Client.Screenshot(x, "c1")
	assert.ErrorIs(t, e, context.Canceled)
	_, f := l.Client.Tree(t.Context())
	assert.FatalOnError(t, f)
	assert.Strings(t, []string{"browsingContext.getTree"}, l.Server.Methods())
}

func TestLadybirdTreeAfterCloseUnavailable(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Client.Close()
	_, e := l.Client.Tree(t.Context())
	assert.True(t, unavailable.Is(e))
}
