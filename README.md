# Gretl — CLI & SDKs

Control local dev services by name or port number. [gretl.dev](https://gretl.dev)

## CLI

```bash
npm install -g @gretl/cli
```

```bash
gr list
gr start api
gr stop frontend
gr restart jobs
gr daemon start
```

[→ cli/](cli/)

## Python

```bash
pip install gretl
```

```python
import gretl
gretl.start("api")
gretl.stop("frontend")
ports = gretl.list()
```

[→ python/](python/)

## Ruby

```bash
gem install gretl
```

```ruby
require "gretl"
Gretl.start("api")
Gretl.stop("frontend")
ports = Gretl.list
```

[→ ruby/](ruby/)

## Go

```bash
go get github.com/slowdutch/gretl-sdks/go
```

```go
client := gretl.New()
client.Start("api")
client.Stop("frontend")
ports, _ := client.Ports()
```

[→ go/](go/)

---

The daemon starts automatically on first use. [Download the desktop app](https://gretl.dev) or install the CLI above.

[gretl.dev](https://gretl.dev)
