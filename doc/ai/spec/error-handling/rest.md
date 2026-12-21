# REST strict server error handling

How a strict-server REST handler turns an error into its typed response. Read
it before writing a REST operation. Which status, which schema and whether
Sentry hears of an error is its class, in the table in `README.md`, Answering
an error; this leaf is how a handler builds the answer.

The server's recovery middleware stays as the net for an unexpected panic. A
service over an external API calls non-Must client methods and answers each
failure; a service over a local store may keep `Must*` and `errors.Panic` and
lean on the net (`service-tool/client.md`).

## Schemas

The OpenAPI spec defines two error schemas (`generated-api.md`):

- `Error`: for an answer Sentry doesn't hear of, the shared
  `go:pkg/web/error_response.Error` (`generated-api.md`, OpenAPI spec
  patterns). `error_response.New(e)` builds every one - a 400 and a 404, a 409
  and a 503 alike - with the message, the class `classify.Carried(e)` names
  and the remedy a `remediable` error carries, so the caller's `refusal.New`
  rebuilds both: it takes a carried class
  (`go:pkg/errors/constant.CarriedClasses`) before the status code, which is
  what keeps `validation`, `ambiguous` and `not_selected` apart on their shared
  400 (`TestRefusalTakesCarriedClassOverStatus`,
  `TestErrorResponseCarriesClassAcrossRefusal`). A handler answers
  `server.Get…400JSONResponse(*error_response.New(e))`, never a literal:
  `restricted_literal` refuses a literal of the type, or of a type built over
  it, anywhere but its own package
- `ErrorResponse`: `error` and `event_identifier`, for a reported answer

## The 4xx answers

oapi-codegen binds the parameters itself and answers 400 before the handler runs
when binding fails. For every quiet class an operation can meet, the spec
declares its status on the `Error` schema, and the handler branches on the class
before anything else. From `pkg/tool/goraidparsed/server/post_generate.go`:

```go
v, e := s.service.Generate(r.Body.Files, date)

if validation.Is(e) {
	return server.PostGenerate400JSONResponse(*error_response.New(e)), nil
}

if not_found.Is(e) {
	return server.PostGenerate404JSONResponse(*error_response.New(e)), nil
}

if e != nil {
	return server.PostGenerate500JSONResponse(*s.answer(x, e)), nil
}
```

An operation that names an existing resource, in its path or its body,
declares a 404; one whose upstream rejects a caller's value declares a 400.
Listing, searching and creating have nothing of the caller's to miss, so an
upstream 404 there stays a reported 500.

Classifying an upstream client lands in one change with the spec's response
for each new class and a handler branch for each, since a class the client
returns before its operation declares it reaches the 500 as a missing branch.

## Reported answers

Everything else answers 500, or the status its class names, such as 503 for a
transport failure no guard stands in front of, through two private methods on
the server that fill the generated `ErrorResponse`:

```go
func (s *Server) answer(
	x context.Context,
	e error,
) *server.ErrorResponse {
	return s.answerMessage(x, e, "")
}

func (s *Server) answerMessage(
	x context.Context,
	e error,
	message string,
) *server.ErrorResponse {
	text, event := classify.Capture(x, s.reporter, e, message)

	return &server.ErrorResponse{Error: text, EventIdentifier: event}
}
```

Reaching `classify.Capture` on REST means a fault, so it reports - unless the
error says it is expected (`README.md`, `Expected() true`), as a caller that
left or a package still being edited does: that answers without a report, the
same as over MCP. A quiet
class arriving there is an operation missing its branch, reported under
`missing <class> branch: <error>` so the issue says what to add. An external
process's output reaches Sentry as the error's own context
(`infrastructure.md`, External processes and batch file removal).
