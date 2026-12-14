---
base: doc/ai/spec
---

# Pillars

The four things every daemon wires the same way - the reporter, the logger,
recovery and telemetry - and where each is built and handed on. Read it before
wiring a daemon's `main` or `Run`, or a component that needs one of them. The
wiring to copy is `pkg/tool/gonetboxd/run.go` (`service-tool/README.md`, Run).

## The four

| Pillar | Built in | Reaches |
|--------|----------|---------|
| Reporter | `main`, the instrument's reporter | workers, recovery, every surface |
| Logger | `main`, the instrument's logger | workers, the lifecycle, the MCP surface |
| Recovery | each layer, from logger and reporter | servers, workers, tools |
| Telemetry | `main`, the instrument's recorder | REST and MCP surfaces |

`main` builds the instrument with `instrument.New`, the daemon's outward
observability in one place - the reporter (Sentry), the recorder (telemetry)
and the logger (Loki) - behind one constructor and one deferred flush
(`entrypoint.md`, The instrument). `Run` takes it as `face.Instrument` rather
than on the option, since an option holds configuration and not constructed
dependencies. It pulls `Reporter()`, `Recorder()` and `Logger()` and hands them
to `daemon.New`; it builds nothing itself, which goaudit's `run_builds_client`
holds. The daemon gives each surface the pillars it uses
(`service-tool/daemon.md`, Surfaces): the MCP surface's mark builder and
transport log through the logger rather than `slog.Default()`
(`logging.md`).

## Built unconditionally

Every daemon builds all four, with no branch on configuration. A daemon's
reporter requires `SENTRY_LOCATOR` and exits at startup without it; only a
binary whose environment we don't control takes the optional reporter
(`entrypoint.md`, Client constructors).

The recorder needs no setting: without `GOTELEMETRY_HOST` it sends to
localhost, over HTTPS unless `GOTELEMETRY_INSECURE` is set. Every deployment
still sets the telemetry variables, because their absence is a deployment
mistake, not an operating mode.

## Recovery

A panic is recovered at the layer it happens in: `main`, an HTTP handler, an
MCP tool or a worker loop (`error-handling/README.md`, Recovery layers).

## Telemetry

Every REST operation and MCP tool call is recorded as an event for
gotelemetryd: REST through `web.RecordingMiddleware` (`generated-api.md`), MCP
through the mark server's `WithRecorder` (`model-context.md`).

Recording is fire-and-forget. Each event is sent on its own goroutine, and a
failed send is dropped without a retry or a Sentry report, so a telemetry
outage never hurts the daemon: strict at startup, tolerant at runtime.
