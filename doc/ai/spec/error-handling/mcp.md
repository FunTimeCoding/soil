---
base: pkg/tool
---

# MCP error handling

How an MCP tool handler turns an error into its answer. Read it before writing
a tool handler. Whether Sentry hears of an error is its class, in the table in
`README.md`, Answering an error; this leaf is how a handler builds the answer.

## Panics

The server builder (`pkg/generative/mark/server`) recovers every tool and
resource handler once, for every daemon. A panic is reported through the
reporter the builder is given, which `New` requires, and answered as an error
the model can read: a tool gets `response.RecoverFail`'s `error` and
`event_identifier`, a resource an error naming the event. A handler adds no
recover of its own.

Recovery makes the answer readable, not the panic fine: a recovered panic is
still a reported anomaly, and the code that panics is a bug to fix at its
cause. A handler translates every error it meets into a tool result, calls no
client method that panics underneath it (the Must/non-Must pair in
`service-tool/client.md`), and checks a step that can panic before running it.

A panic inside a peer guard's `Attempt` unwinds through it before the builder
recovers it. The guard releases the trial it admitted and records no outcome,
since a panic is a bug rather than evidence about the peer, so the next caller
is admitted (`TestPanickingTrialLeavesNextTrialAdmitted`).

## Bad parameters

A parameter the model got wrong is answered on the spot with `response.Fail`,
which formats its message like `fmt.Sprintf`. From goprometheusd's `query`:

```go
if a.Query == "" {
	return response.Fail("query is required")
}
```

## Everything else: answer and answerMessage

Every other error a handler meets, from a service, a store, a client or local
file I/O, goes to one of two private methods on the server, each in its own
file:

```go
func (s *Server) answer(
	x context.Context,
	e error,
) (*mcp.CallToolResult, error) {
	return s.answerMessage(x, e, "")
}

func (s *Server) answerMessage(
	x context.Context,
	e error,
	message string,
) (*mcp.CallToolResult, error) {
	return response.AnswerMessage(x, s.reporter, e, message)
}
```

`response.AnswerMessage` reads the class table. A quiet class fails the tool
with the message alone; a reported one goes to Sentry and answers JSON carrying
`error` and `event_identifier`, so the model can look the event up through the
Sentry tools in the same conversation.

`answerMessage` is for a tool that does several things, where the message says
which one failed, such as adding, removing or replacing tags in one call. A
single-step tool calls `answer(x, e)`; the tool's own name is not a context.

An inline class branch before the answer goes when the answer says the same
or better, and stays when it rewords or reclassifies the error.

Daemons not yet moved still carry `captureFail`, which reports every error
with the message it is given through `response.CaptureFail`, and
`captureDetail`, which hands to `response.Answer`, the same table under the
old names.

## Typed errors from clients

`detail_error.Detail` (`pkg/web/detail_error/`) carries an upstream's `Detail`
and `Status`. A library client converts its own error types into it at the
boundary, and its `Detail` is the message a surface relays. It implements
`face.ContextProvider`, so Sentry gets its fields (`infrastructure.md`, Sentry
context).
How a requester client reads an upstream's own message is `external-api.md`.
