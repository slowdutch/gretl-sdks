# gretl-go

Go SDK for [Gretl](https://gretl.dev) — control local services by name or port number.

## Install

```bash
go get github.com/slowdutch/gretl-go
```

## Quick start

```go
import "github.com/slowdutch/gretl-go"

// Register a service
gretl.Register(gretl.Service{
    Name:  "jobs-server",
    Port:  7401,
    Group: "@jobs",
})

// Resolve a name to a URL
url, _ := gretl.URL("jobs-server")

// Wait for a service to be up
gretl.WaitFor("postgres", 30*time.Second)

// Start / stop by name
gretl.Start("jobs-server")
gretl.Stop("jobs-server")
```

## Requirements

The Gretl desktop app or daemon must be running. Download free at [gretl.dev](https://gretl.dev).

## Links

- [gretl.dev](https://gretl.dev)
- [GitHub monorepo](https://github.com/slowdutch/Gretl)
- [npm: @gretl/sdk](https://www.npmjs.com/package/@gretl/sdk)
- [PyPI: gretl](https://pypi.org/project/gretl/)
- [RubyGems: gretl](https://rubygems.org/gems/gretl)
