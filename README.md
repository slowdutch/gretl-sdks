# Gretl SDKs

Client libraries for [Gretl](https://gretl.dev) — control local dev services by name or port number.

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
go get github.com/slowdutch/gretl-go
```

```go
client := gretl.New()
client.Start("api")
client.Stop("frontend")
ports, _ := client.Ports()
```

[→ go/](go/)

---

The daemon starts automatically if it's not already running. Install the CLI first:

```bash
npm install -g @gretl/cli
```

[gretl.dev](https://gretl.dev) · [CLI repo](https://github.com/slowdutch/gretl-cli)
