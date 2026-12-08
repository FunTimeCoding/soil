# Locator

`pkg/web/locator` builds every URL in the tree. Read it before building a URL
or giving a client its address. A URL is never concatenated by hand, such as
`"https://" + host`.

## Building one

`locator.New(host)` starts from HTTPS; `Insecure()` switches to HTTP and
`Port(p)` adds a port. The constructor depends on where the address comes from:

| Address from | Constructor |
|--------------|-------------|
| a host name | `locator.New(host)` |
| host, port and insecure environment variables | `locator.Environment(...)` |
| a configured URL with scheme and port | `locator.NewOrigin(url)` |
| a host, a port and a secure flag | `locator.NewEndpoint(host, port, secure)` |

A daemon client's `NewEnvironment` passes its three environment constants,
as `pkg/tool/gomonitord/client/new_environment.go` does:

```go
return New(
	locator.Environment(
		constant.HostEnvironment,
		constant.PortEnvironment,
		constant.InsecureEnvironment,
	),
	environment.Required(constant.TokenEnvironment),
)
```

`Path` and `Base` take a format and its arguments, as `fmt.Sprintf` does.

## A stored base

A locator a client keeps is copied before it is built on, because every builder
method changes the locator it is called on. A client usually hands its base to
`requester.New`, which copies it for each request (`entity-wrapper.md`, The
basic client). A generated client takes the full URL with its scheme,
`locator.New(host).String()`, never a bare host name.
