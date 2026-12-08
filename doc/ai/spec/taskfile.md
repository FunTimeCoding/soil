---
hosts: taskfile.dev
---

# Taskfile Spec

How a repository's `taskfile.yaml` is laid out for [Task](https://taskfile.dev),
and how gohook and CI run it. Read it before adding a task, a hook job or a
workflow; soil's own `taskfile.yaml` is the one to copy.

## Tasks

`task` alone runs `default`, which is lint, test and build; `pre-push` is lint
and test.

| Task | Runs |
|------|------|
| `lint` | golangci-lint, then `gocheck --fix` |
| `lint-check` | the same without writing (`doc/ai/runbook/lint.md`) |
| `test` | `gotestsum` over `./...` with the `local` tag |
| `build` | gobuild (`build.md`) rather than `go build` |
| `check` | gosec |
| `generate` | two `oapi-codegen` lines per daemon (`generated-api.md`) |
| `update` | `gomodule update` |

Every task is `silent: true`, and a command longer than one line is a `|`
block scalar. A `tool` task, installing what a CI job needs, exists only where
a CI job runs it.

## Git hooks

gohook runs the hooks in `strata/tool/gohook.yaml`, or `.gohook.yaml` at the
root, once `gohook install` has wired them. Each hook is a list of jobs: a
`run` command and an optional `paths` list. A job with paths runs only when a
matching file changed since the upstream ref, which is how a repository with
several toolchains keeps each hook to the work that changed. Soil's whole file:

```yaml
pre-push: [{run: 'task pre-push'}]
```

## CI

`.github/workflows/build.yml` tidies modules, builds and tests on every push
and pull request to main. The Go version comes from `go.mod` through
`go-version-file`, not from the workflow. A daemon that ships a container has
its own workflow, named after the service, which builds with gobuild and pushes
the image on a `v*` tag.
