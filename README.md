# dgs-market

Shows market quotes and instrument charts in a browser. One Go binary reads
market data from one source, keeps it in memory and updates open pages as it
changes. It stores nothing on disk.

[docs/design.md](docs/design.md) describes how it works and how to add a source.

## Demo

Needs the Go version in [go.mod](go.mod), Node.js with npm, and Git.

```sh
make demo
```

Then open <http://localhost:8080>. The instruments and prices are invented.

## Configuration

One YAML file, given with `-config`. Copy
[config.example.yaml](config.example.yaml), which explains every key and holds
the recommended values; the program has no defaults of its own. To check a file
without serving:

```sh
bin/dgs-market -config config.yaml -check
```

`source` names where the data comes from:

- `hub`: a data hub over HTTP. Its bearer token is read from the environment
  variable that `token_env` names, never from the file.
- `udf`: any service that speaks TradingView's UDF protocol. [docs/udf.md](docs/udf.md)
  has what is used of it and the options.
- `sample`: files such as those in [examples/demo](examples/demo).

## Deployment

```sh
docker run --pull always --read-only -p 127.0.0.1:8080:8080 -e HUB_TOKEN \
  -v "$PWD/config.yaml:/etc/dgs-market/config.yaml:ro" ghcr.io/d0u9/dgs-market:1
```

Each push to `master` that passes the checks publishes its last commit, for
`linux/amd64` and `linux/arm64`:

| Tag | What it is |
| --- | --- |
| `1` | The newest build that works with a deployment of version 1. Use this one |
| `latest` | The newest build, across breaking changes too |
| `sha-<commit>` | The build of one commit, by its full hash; to pin or go back |

To build it yourself: `docker build -t dgs-market .`

- In the container, set `server.listen` to `:8080`; on `127.0.0.1` it cannot be
  reached from outside.
- Add the public host name to `server.allowed_hosts`. Other names get status 403.
- The container's user has no privileges and must be able to read the
  configuration file.
- It needs no volume. After a restart, data is loaded again.

Put a reverse proxy in front for HTTPS:

- **It must not buffer `text/event-stream`**, or pages do not update.
- It must pass on the original `Host` header.
- It should offer HTTP/2. Over HTTP/1.1 a browser opens only a few connections to
  one host, and each visible tab holds one.
- **There is no sign-in.** Anyone who can reach the server can see its data, so
  limit access in the proxy or the network if that matters.

## Development

`make check` runs every check and must pass before a commit.
[AGENTS.md](AGENTS.md) holds the rules of this repository.

## License

[MIT](LICENSE)
