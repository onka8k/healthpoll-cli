# healthpoll-cli

Small poller for HTTP health endpoints. It reads an INI file, hits every
endpoint on an interval, and prints one row per check so you can see which
RPC node went sideways without opening five terminals.

## Behaviour

- endpoints are polled concurrently, `--workers` sets how many are in flight
- a check is healthy when the status code matches `expect` (default 200)
- each endpoint gets its own timeout, `--timeout` overrides all of them
- results keep file order even though checks run in parallel
- `--json` prints one JSON summary per round, handy for piping into jq
- exit code is 2 when any endpoint in the last round failed, 0 otherwise
- Ctrl-C stops after the current round, partial rounds are not printed

## Usage

```
healthpoll endpoints.ini --interval 5s
```

```
[gateway]
url = https://rpc.internal/health
timeout = 2s
expect = 200
header.X-Node = gateway-a

[archive]
url = https://archive.internal/healthz
method = HEAD
```

One round only, JSON output:

```
healthpoll endpoints.ini --once --json
```

## Caveats

- no retries, a single failure shows up immediately
- INI parsing is deliberately small: sections, `key = value`, `#` comments
- response bodies are drained and discarded, only the status matters

## Tests

```
go test ./...
```

Source: https://github.com/onka8k/healthpoll-cli
