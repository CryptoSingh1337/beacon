# Distribution plane

Pushes flag changes to SDKs. [Centrifugo](https://centrifugal.dev) holds every SDK connection; this module is the Go
library the [control plane](../control-plane-server/README.md#sdk) talks to Centrifugo with, plus Centrifugo's config.

## Running Centrifugo

```sh
docker compose up -d
```

- Runs `centrifugo/centrifugo:v6.10.3` on `127.0.0.1:8000` with `config.json`. SDKs load their state through
  Centrifugo's `GetState` support, which needs 6.8.0 or later.
- The admin UI is at `http://localhost:8000`, with the password in `config.json`.
- The memory engine keeps history inside the container, so a restart starts a new epoch and every SDK reloads its
  state.

## Configuration

| Key in `config.json`           | Value                                                                                      |
|--------------------------------|--------------------------------------------------------------------------------------------|
| `client.token.hmac_secret_key` | Verifies SDK tokens: the control plane's `distribution.token_secret`                       |
| `http_api.key`                 | Guards the HTTP API: the control plane's `distribution.api_key`                            |
| `client.allowed_origins`       | Browser origins allowed to connect                                                         |
| `flags` namespace              | The environments' channels: `history_size: 100`, `history_ttl: 1h`, `force_recovery: true` |
| `dashboard` namespace          | `history_size: 50`, `history_ttl: 300s`, `force_recovery: true`; nothing publishes to it   |

- No namespace allows subscribing without a token, so an SDK joins only the channel its subscription token names.
- A reconnecting SDK gets every publication it missed from the `flags` history, up to 100 within the last hour. Past
  that it reloads its state.

## Library

Package `distribution`, in `distribution.go`:

| Function                                | Does                                                                                             |
|-----------------------------------------|--------------------------------------------------------------------------------------------------|
| `New(Config)`                           | A gocent client for `ApiUrl` and `ApiKey`, 2-second requests, and an HMAC key from `TokenSecret` |
| `Channel(environmentId)`                | `flags:<environmentId>`, the only place channel names are built                                  |
| `IssueTokens(subject, environmentId)`   | A connection and a subscription token, same `sub` and `exp`, `TokenTTL` from now                 |
| `StreamPosition(ctx, environmentId)`    | The channel's current `offset` and `epoch`                                                       |
| `PublishFlag(ctx, environmentId, flag)` | Publishes `{"type": "flag.upserted", "flag": ...}`; a cancelled `ctx` doesn't stop it            |

`Flag`, `Rule` and `Rollout` are the shape SDKs receive, the same as the flags in the control plane's `sdk-state`.

## Development

`go test ./...` runs the tests against a fake Centrifugo API, so nothing needs to be running. The module is in the
root `go.work`, and the control plane imports it through a `replace` directive.
