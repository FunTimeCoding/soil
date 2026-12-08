# Example Spec

How usage examples for a library are laid out: the functions under
`<path>/example/` and the entry points in `cmd/example/` that run them. Read it
before adding an example; `cmd/example/gw2/main.go` is the shape to copy.

## Examples

A client package gets an `<path>/example/` package when there is a real usage
scenario to show, never an empty or contrived one to fill the slot. Each
example is an exported function, such as `Runner()` in
`pkg/gitlab/example/runner.go`, which builds the client from the environment
and prints what it reads.

An example that needs private helpers becomes a package of its own under
`example/`: `pkg/atlassian/jira/example/search/` exports `Search()` and keeps
`searchOwn` and its siblings private.

## Entry points

`cmd/example/<name>/main.go` is one file, because `go run main.go` compiles
only the file it is given. It holds no helpers and no logic of its own: `main`
calls example functions, and whatever they need lives with them in `pkg`. One
entry point can run several packages' examples, as `cmd/example/git/` runs the
GitHub and GitLab ones.

The example being worked on runs at the top, and the rest wait in one
`if false` block below it:

```go
func main() {
	example.Guild()

	if false {
		example.Account()
		example.World()
	}
}
```
