# Go SDK

A proof of concept of the Go service SDK. It connects to the [distribution plane](../distribution-plane/README.md)
with a project API key, keeps one environment's flags in memory and logs each change. It doesn't evaluate flags yet.

## Running it

Needs the control plane and Centrifugo running ([Quick start](../control-plane-server/README.md#quick-start)), and a
project [API key](../control-plane-server/README.md#api-keys) with `environment:read`.

```sh
GOWORK=off BEACON_API_KEY=bcn_... BEACON_PROJECT_KEY=x7Qm3kV2T0ab9LwZp4R1sA BEACON_ENVIRONMENT_KEY=production go run .
```

In PowerShell, set each variable first, such as `$env:GOWORK = 'off'`, then `go run .`.

| Variable                 | Default                                    | Meaning                         |
|--------------------------|--------------------------------------------|---------------------------------|
| `BEACON_URL`             | `http://localhost:9090`                    | The control plane               |
| `BEACON_CENTRIFUGO_URL`  | `ws://localhost:8000/connection/websocket` | Centrifugo's WebSocket endpoint |
| `BEACON_API_KEY`         | Required                                   | A project API key               |
| `BEACON_PROJECT_KEY`     | Required                                   | The key's project               |
| `BEACON_ENVIRONMENT_KEY` | Required                                   | The environment's key           |

The module isn't in the root `go.work`, since services use it on its own, so build and run it with `GOWORK=off`.

## How it stays in sync

1. It calls the [`tokens`](../control-plane-server/README.md#sdk) route once to learn its channel. After that
   centrifuge-go asks for tokens through `GetToken` when it connects and when Centrifugo asks it to refresh. A pair is
   reused until 30 seconds before it expires (`tokenRefreshMargin` in `client.go`).
2. On its first subscribe, `GetState` loads the `state` route, replaces the flags, and subscribes from its `offset` and
   `epoch`.
3. Each publication replaces one flag, by key.
4. After a reconnect Centrifugo replays what the SDK missed. When it can't, because its history is gone or the gap is
   too long, `GetState` loads the state again.
5. A `401`, `403` or `404` from Beacon stops it (`centrifuge.ErrUnauthorized`), as when its key is revoked. Other
   failures are retried, Centrifugo being down at start included.
