# odata-recorder

Record the traffic between an OData client and an OData service, replay it
reproducibly without the service, and build a stateful OData mock service from
it. Integration tests then run without a permanently reachable production or
test server.

The image is the same program as the release binary, started with the command
`start`. It is aimed at developers, testers and CI systems.

## What it does

The mode is chosen with the environment variable `MODE`:

| `MODE` | What the service does |
|---|---|
| `record` | Forwards requests to the upstream service (`UPSTREAM_URL`) and records the exchanges in recording sessions. |
| `replay` | Answers requests from the recordings, without the upstream. Requests are assigned to a workspace and a replay session by three request headers. |
| `mock` | Answers requests from the imported data of a workspace, with create, read, update and delete, query options, isolated workspaces and snapshots. This is the default. |
| `hybrid` | Answers like `mock` first. Only where you allow it, it falls back to the recordings or to the upstream. |

An admin interface (separate address, bearer token) manages sessions, imports,
workspaces and snapshots. HTTPS is available for the service and for the admin
interface.

## OData versions and limits

- **OData V4** (JSON, with XML metadata) is the main scope: all four modes.
- **OData V2** is supported read-only: `record`, `replay` and `mock`. The mock
  answers `GET` and `HEAD` only; a write is rejected with HTTP 501. `hybrid`
  does not start for a V2 service. The service version is a setting
  (`SERVICE_ODATA_VERSION`), not detected.
- Recorded bodies: JSON, the XML of `$metadata`, and the text of `$count` and
  `$value`. Other types, for example `$batch` with `multipart/mixed`, are
  forwarded but not stored. Whether a recording is complete stays visible
  (`incomplete` sessions); the tool does not pretend to be complete.
- One process per data directory. Two processes on the same data directory
  are not supported.
- It does not simulate arbitrary business logic of the original service, and it
  is not an HTTP proxy for absolute-form requests.

## Tags and platforms

| Tag | Meaning |
|---|---|
| `vX.Y.Z` | one release, for example `v1.0.0`; a pre-release carries a suffix such as `-rc.3` |
| `latest` | the newest stable release; never a pre-release |

Platforms: `linux/amd64` and `linux/arm64`. Docker picks the platform of your
machine. The same image is also published as `ghcr.io/pt9912/odata-recorder`.
For pipelines, pin the image index digest named in the text of the GitHub
release instead of a tag.

## Quick start

Record an upstream. The data lives in the volume `/data`:

```sh
docker run -d --name recorder \
  -v odata-daten:/data \
  -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 \
  -e MODE=record \
  -e UPSTREAM_URL=http://upstream.example/odata \
  -e LISTEN=0.0.0.0:8080 \
  -e ADMIN_LISTEN=0.0.0.0:8081 \
  -e ADMIN_ALLOW_PLAINTEXT=true \
  pt9912/odata-recorder:latest
```

Send your client requests to `http://127.0.0.1:8080` instead of the upstream.
Read the admin token and call the admin interface on port 8081:

```sh
docker cp recorder:/data/admin.token .
```

Then close the recording session, import it, create a workspace, and restart
the container with `MODE=replay` (or `MODE=mock`) on the same volume. The full
round trip is in the user manual (linked below, in German).

Other commands go after the image, for example
`docker run --rm pt9912/odata-recorder:latest version`. Without an argument the
container runs `start`. The image has no shell. It runs as user and group
`65532`, never as root.

## Settings

All settings are environment variables. The most used ones:

| Variable | Meaning |
|---|---|
| `MODE` | `record`, `replay`, `mock` or `hybrid`; default `mock` |
| `UPSTREAM_URL` | URL of the upstream service; `record` requires it |
| `LISTEN` | `host:port` of the service; default is loopback inside the container, so a published port does not answer until you set e.g. `0.0.0.0:8080` |
| `PUBLIC_BASE_URL` | public base of generated links; `mock` and `hybrid` require it when `LISTEN` is not loopback |
| `ADMIN_LISTEN` | `host:port` of the admin interface; default `127.0.0.1:8081` |
| `DATA_DIR` | data directory; the image sets `/data` |
| `SERVICE_ODATA_VERSION` | `4.0` (default) or `2.0` |
| `LISTEN_TLS_CERT`, `LISTEN_TLS_KEY` | PEM files for HTTPS of the service |
| `ADMIN_TLS_CERT`, `ADMIN_TLS_KEY` | PEM files for HTTPS of the admin interface |
| `SHUTDOWN_TIMEOUT` | time running exchanges get on stop; default `10s` |

The user manual lists every setting with its default. A mounted directory of
your machine must be writable for user `65532`. `docker stop` sends `SIGTERM`;
the service ends in order with exit code 0. Use `docker stop -t 30` if running
exchanges should be awaited longer.

## Security notes

- The admin interface needs the bearer token from `admin.token` in the data
  directory on every request except `GET /healthz`. The service creates a
  random 256-bit token on first start. The token protects the admin
  interface only as far as the address does: it does not limit attempts.
- Without settings, the service and the admin interface listen on loopback
  only. A non-loopback `ADMIN_LISTEN` requires a TLS certificate pair or the
  explicit `ADMIN_ALLOW_PLAINTEXT=true`, as in the quick start above. That
  example is meant for a published port bound to `127.0.0.1`; do not publish
  the plaintext admin port on a public address.
- When recording, the service redacts known secrets (headers such as
  `Authorization`, query parameters, JSON values) before storing them.
  Extend the lists with `REDACT_HEADERS`, `REDACT_QUERY_PARAMS` and
  `REDACT_JSON_PATHS` for your service; the redaction has known gaps (for
  example parts of an asynchronous `$batch`), which the manual lists. Core
  dumps, swap and body logging in middleware are the operator's
  responsibility.
- Values that a client writes in `mock` or `hybrid` are stored unchanged. Use
  test data only; you decide what data may be recorded.
- `UPSTREAM_URL` takes no credentials, query or fragment.

## Links

- Source and issues: https://github.com/pt9912/odata-recorder
- Releases (binaries, notes, image digest): https://github.com/pt9912/odata-recorder/releases
- User manual (German): https://github.com/pt9912/odata-recorder/blob/main/docs/user/benutzerhandbuch.md
- Homebrew: `brew install pt9912/odata-recorder/odata-recorder`

## License

MIT. See the [LICENSE](https://github.com/pt9912/odata-recorder/blob/main/LICENSE) file.
