# gretl

Ruby SDK for [Gretl](https://gretl.dev) — control your local ports and services from Ruby scripts, Rakefiles, or test suites.

## Installation

```bash
gem install gretl
```

Or in your Gemfile:

```ruby
gem "gretl"
```

## Requirements

Gretl must be running — either the [desktop app](https://gretl.dev) or the CLI daemon:

```bash
npm install -g @gretl/cli
gr daemon start
```

## Usage

```ruby
require "gretl"

client = Gretl::Client.new

# List all ports
client.ports
# => [#<PortInfo "Frontend" :3000 running>, #<PortInfo "API Server" :3001 running>, ...]

# Only running / stopped ports
client.active
client.inactive

# Find a port by number or name
client.port("3000")
client.port("frontend")

# Start / stop by name or port number
client.start("frontend")
client.stop("3000")

# Start / stop an entire group
client.start_group("lighthouse-webapp")
client.stop_group("lighthouse-webapp")

# Get status of a group
client.status_group("lighthouse-webapp")
# => [#<PortInfo "Frontend" :3000 running>, ...]

# Remove a port from monitoring
client.remove("3000")

# Wait for a port to come up (e.g. in tests)
client.wait_for_active("frontend", timeout: 30)
client.wait_for_inactive("frontend", timeout: 10)
```

## PortInfo fields

| Field | Type | Description |
|---|---|---|
| `port` | Integer | Port number |
| `name` | String | Human-readable name |
| `active` | Boolean | Whether the port is currently listening |
| `pid` | Integer\|nil | Process ID |
| `process` | String\|nil | Process name |
| `has_command` | Boolean | Whether a start command is configured |
| `group` | String\|nil | Group name |
| `is_docker` | Boolean | Whether the port is a Docker container |
| `links` | Array | Associated port links |

Helper methods: `running?`, `stopped?`

## Use in tests

```ruby
require "gretl"

RSpec.describe "my API" do
  before(:all) do
    @gretl = Gretl::Client.new
    @gretl.start("api-server")
    @gretl.wait_for_active("api-server", timeout: 15)
  end

  after(:all) { @gretl.stop("api-server") }

  it "responds to health check" do
    # your test here
  end
end
```

## Links

- [gretl.dev](https://gretl.dev)
- [CLI & desktop app](https://gretl.dev)
- [Node.js SDK](https://www.npmjs.com/package/@gretl/sdk)
- [Python SDK](https://pypi.org/project/gretl/)
