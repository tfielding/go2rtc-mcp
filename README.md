# go2rtc-mcp

[![ci](https://github.com/tfielding/go2rtc-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/tfielding/go2rtc-mcp/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A small, read-only [MCP](https://modelcontextprotocol.io) server that lets an AI assistant take
live snapshots from cameras managed by [go2rtc](https://github.com/AlexxIT/go2rtc).

```
MCP client (e.g. Llamero) ⇄ go2rtc-mcp ⇄ go2rtc
        POST /mcp (Streamable HTTP)      /api/streams, /api/frame.jpeg
```

## Tools

| Tool | Input | Returns |
|---|---|---|
| `list_cameras` | none | Camera names, e.g. `{"cameras": ["driveway", "front_door"]}` |
| `get_snapshot` | `camera`, optional `width` | A live JPEG as MCP image content, plus a timestamp line |
| `get_snapshots` | optional `cameras` (default: all), optional `width`, optional `separate` | One picture: the cameras in a numbered grid, plus a list of which number is which camera. With `separate: true`, one labelled JPEG per camera instead |
| `camera_status` | optional `cameras` (default: all), optional `check` | Per camera: `state`, `video` / `audio` codecs while streaming, `viewers` |

`get_snapshots` returns all the cameras as **one picture**: a numbered grid of 16:9 tiles (within
1280x720 by default; `width` sets the whole grid's width), each tile labelled `1) driveway`, with a
list of which number is which camera and when each frame was taken. Many local vision models handle
one image much better than several, and one picture costs far less context. Each frame is fetched
from go2rtc at its tile's width, frames keep their shape (portrait doorbells are letterboxed), and
`GRID_LABEL_POSITION` moves the labels clear of your cameras' own on-screen text. With
`separate: true` you get one image per camera, as before.

A camera that fails (e.g. offline) gets an empty "offline" tile and is reported in the text; the
others are still returned. It is only an error if every camera fails.

`state` is `streaming` when go2rtc is receiving video (so the camera is online) or `idle` when
nothing is watching it. go2rtc only connects to a camera while something watches, so `idle` is normal
and says nothing about the camera. `check: true` takes a small test frame from each idle camera and
reports `online` or `offline` instead. go2rtc doesn't report resolution, so `camera_status` doesn't either.

Snapshots for the same camera and width within `SNAPSHOT_CACHE` reuse one frame (its timestamp
shows when it was taken), and simultaneous requests share a single fetch. This protects cameras from
a model that calls tools in a loop. Failed snapshots aren't cached.

All tools are marked read-only. There is no way to add, change or delete streams.

## Safety

- **Names only.** Stream sources in go2rtc usually contain camera usernames, passwords and IPs.
  Sources never leave the server. `camera_status` decodes only codec descriptions and counts from
  `/api/streams`; URLs, addresses, SDP and user agents are dropped while parsing, and `check`
  returns only online/offline, never go2rtc's error text.
- **Known cameras only.** The snapshot tools only accept names returned by `list_cameras`, so a client
  can't make go2rtc open an arbitrary URL.
- **Optional camera allowlist** (`CAMERAS`) to expose only some cameras.
- **Optional bearer token** (`AUTH_TOKEN`) for MCP clients.
- Runs as a non-root user in a minimal image with no shell.

## Configuration

| Variable | Default | |
|---|---|---|
| `GO2RTC_URL` | required | go2rtc API, usually `http://<host>:1984` |
| `GO2RTC_USERNAME` / `GO2RTC_PASSWORD` | none | If go2rtc's API has basic auth |
| `CAMERAS` | all | Comma-separated allowlist (case-insensitive) |
| `EXCLUDE_CAMERAS` | none | Comma-separated names or patterns to hide, e.g. `*_sub` for substreams (case-insensitive; `*`, `?`, `[...]`) |
| `SNAPSHOT_WIDTH` | `1280` | Default width; `0` = native resolution |
| `MAX_WIDTH` | `1920` | Cap on the width a client may request; `0` = no cap |
| `GO2RTC_TIMEOUT` | `20s` | Limit for each go2rtc request, including connecting to an idle camera |
| `SNAPSHOT_CACHE` | `2s` | Reuse a camera's frame for this long instead of asking the camera again; `0` = off |
| `GRID_LABEL_POSITION` | `bottom-left` | Corner for the `get_snapshots` grid labels: `top-left`, `top-right`, `bottom-left` or `bottom-right`. Pick one clear of your cameras' own timestamp |
| `AUTH_TOKEN` | none | Require `Authorization: Bearer <token>` on `/mcp` |
| `LISTEN_ADDR` | `:8090` | |

## Run

```yaml
services:
  go2rtc-mcp:
    image: ghcr.io/tfielding/go2rtc-mcp:latest
    restart: always
    healthcheck:
      test: ["CMD", "/go2rtc-mcp", "-healthcheck"]
      interval: 1m
      timeout: 15s
      start_period: 30s
    environment:
      - GO2RTC_URL=http://<go2rtc-host>:1984
```

MCP clients on the same Docker network connect to `http://go2rtc-mcp:8090/mcp`.
`GET /healthz` returns 200 when go2rtc is reachable. The image has no shell or curl, so the
`healthcheck:` above runs `go2rtc-mcp -healthcheck`, which checks `/healthz` from inside the container.
With it, other services can wait for go2rtc-mcp with
`depends_on: {go2rtc-mcp: {condition: service_healthy}}`.

go2rtc's API listens on port 1984 by default. If go2rtc runs in another container, either put
go2rtc-mcp on the same Docker network and use that container's name as the host, or publish
port 1984.

Quick check that snapshots work, before involving MCP at all:

```bash
curl -o test.jpg "http://<go2rtc-host>:1984/api/frame.jpeg?src=<camera>"
```

Locally:

```bash
GO2RTC_URL=http://<go2rtc-host>:1984 go run .
```

Check before restarting: `go2rtc-mcp -check` (with Docker: `docker compose run --rm go2rtc-mcp
-check`) loads the config the same way, then tries go2rtc without starting the server: whether it
answers and which cameras it has, and any `CAMERAS` or `EXCLUDE_CAMERAS` entries that match no
camera. It exits 1 only when the config is invalid; a go2rtc that doesn't answer is a warning.

## Install without Docker

```bash
go install github.com/tfielding/go2rtc-mcp@latest
go2rtc-mcp -version
```

## Develop

```bash
go test -race ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full set of checks CI runs, and
[SECURITY.md](SECURITY.md) for reporting vulnerabilities. Changes are listed in
[CHANGELOG.md](CHANGELOG.md).

Tests run the real MCP client from the official Go SDK against the server and a fake go2rtc.

## License

MIT. Third-party licenses are in `THIRD_PARTY_LICENSES` (also copied into the image at `/licenses`).
