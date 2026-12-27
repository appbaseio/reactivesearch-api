# Development

How to build, run and test ReactiveSearch API from source. To only run it, see the [quick start](../README.md#quick-start).

## Build and run

You need [Git](https://git-scm.com/downloads), [Go](https://go.dev/doc/install) 1.27.5 or higher, a C compiler and a running Elasticsearch or OpenSearch cluster.

```sh
git clone https://github.com/appbaseio/reactivesearch-api.git
cd reactivesearch-api
make
```

This creates `build/reactivesearch`. Set `ES_CLUSTER_URL`, `USERNAME` and `PASSWORD` in `config/manual.env`, then start the server:

```sh
./build/reactivesearch --env=config/manual.env --log=info
```

To run it without building a binary first:

```sh
go run main.go --env=config/manual.env --log=info
```

`make clean` removes the `build` folder. See [environment variables](env-vars.md) for the settings the server reads.

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `--env` | `.env` | File with environment variables, one `KEY=VALUE` per line |
| `--log` | `error` | Log level: `error`, `info` or `debug` |
| `--addr` | `0.0.0.0` | Address to listen on |
| `--port` | `8000`, or `PORT` if set | Port to listen on |
| `--https` | `false` | Serve [HTTPS](#https) instead of HTTP |
| `--enable-logs` | `true` | Record requests for the request logs. Turn it off to save memory |
| `--diff-logs` | `false` | Store request logs as differences between stages. Uses noticeably more CPU at high request rates |
| `--profiling` | `false` | Turn on the [profiling](#profiling) endpoints |
| `--enable-telemetry` | off | Send usage data to the server set in `ACCAPI_URL`. Off unless you set it, or the `ENABLE_TELEMETRY` environment variable, to `true` |
| `--enable-dd-tracing` | `false` | Send traces to Datadog |
| `--disable-health-check` | `false` | Turn off the server's check of itself |
| `--create-schema` | `false` | Write the query API's JSON schema to `schema/latest` and exit |
| `--version` | `false` | Print the version and exit |

Run `./build/reactivesearch --help` for the full list.

## Logging

- `error`: errors only
- `info`: basic information
- `debug`: the most detail, including requests to Elasticsearch

## Profiling

Start the server with `--profiling`. The endpoints are under `/debug/pprof`.

- **CPU:** `/debug/pprof/profile` waits 30 seconds and returns a profile.
- **Heap:** `/debug/pprof/heap` returns the memory use at that moment.

To open either one as a web page with a flame graph:

```sh
go tool pprof -http=":8080" http://localhost:8000/debug/pprof/profile
go tool pprof -http=":8080" http://localhost:8000/debug/pprof/heap
```

## HTTPS

Set `HTTPS_CERT` and `HTTPS_KEY` in the environment file to your certificate and private key, then start the server with `--https`:

```sh
./build/reactivesearch --env=config/manual.env --https
```

The certificates in the `sample` folder have expired. For local testing, make your own, for example with [mkcert](https://github.com/FiloSottile/mkcert).

## JWT

To load the public key for [JWT sign-in](access-control.md#jwt) on startup, set `JWT_RSA_PUBLIC_KEY_LOC` to the path of the key file. `config/manual.env` points to a sample key, `sample/rsa-public`. You can also set the key while the server runs, with `PUT /_public_key`.

## Tests

These tests run on every pull request and need no cluster:

```sh
go test ./plugins/rules ./plugins/pipelines ./plugins/openai
```

To run all of them, start an Elasticsearch cluster first. Some fail without one.

```sh
go test -p 1 ./...
```

`scripts/smoke-minimal.sh` checks a running server that uses the `minimal` setup profile.

## Elasticsearch API definitions

The routes for Elasticsearch's own APIs come from the JSON files in `plugins/elasticsearch/api`. They're compiled into `plugins/elasticsearch/static/api.go`. After changing one, install [go-bindata](https://github.com/go-bindata/go-bindata) and run:

```sh
cd plugins/elasticsearch && go-bindata -o static/api.go -pkg static api/
```

go-bindata isn't needed to build the server, so it isn't in `go.mod`.

## Adding a plugin

The server is made of plugins, one folder each under `plugins`. See [plugins](plugins.md).
