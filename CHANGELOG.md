# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- `-check` flag: load the config and try go2rtc without starting the server, so a mistake shows up
  before a restart: whether go2rtc answers and which cameras it has, and any `CAMERAS` or
  `EXCLUDE_CAMERAS` entries that match no camera. It exits 1 only when the config is invalid;
  a go2rtc that doesn't answer is a warning.
- `-healthcheck` flag for Docker's `healthcheck:`: checks the running server's `/healthz` from inside the
  container (the image has no shell or curl) and exits 0 when healthy. Lets other services use
  `depends_on` with `condition: service_healthy`.

## [0.3.0] - 2026-11-06

### Changed
- `get_snapshots` returns one picture by default: the cameras in a numbered grid, with a list of
  which number is which camera. Local vision models handle one image better than several, and it
  costs far less context. Each frame is fetched at its tile's width; a camera that fails gets an
  empty tile. `separate: true` returns one image per camera as before. `GRID_LABEL_POSITION` sets
  the corner for the labels (default bottom-left).

## [0.2.0] - 2026-11-01

### Added
- `get_snapshots` tool: snapshots from several cameras (or all) in one call, fetched in parallel.
  A camera that fails is reported without failing the others.
- `camera_status` tool: each camera's state (`streaming`, `idle`, or with `check` `online` /
  `offline`), its video and audio codecs and viewer count.
- `EXCLUDE_CAMERAS`: hide cameras by name or pattern, e.g. `*_sub` to drop substreams.
- `SNAPSHOT_CACHE` (default `2s`): a camera's frame is reused for this long, and simultaneous
  requests share one fetch, so a looping model can't hammer cameras.
- `GO2RTC_TIMEOUT` (default `20s`, previously fixed): limit for each go2rtc request. Snapshots that
  time out now say so instead of a generic error.

### Security
- Snapshot errors no longer pass go2rtc's error text to the client, since it can contain camera
  addresses or source URLs. Clients now see "camera X is offline or unreachable"; the details are
  logged by go2rtc-mcp.

### Changed
- Docker `:latest` now points to the newest release. Builds from `main` are published as `:edge`,
  and releases also get a `major.minor` tag (e.g. `:0.1`).

## [0.1.0] - 2026-10-29

### Added
- Read-only MCP server (Streamable HTTP) for go2rtc with `list_cameras` and `get_snapshot`.
- Stream sources (which contain camera credentials) are never exposed; only known camera names
  are passed to go2rtc.
- Optional camera allowlist, bearer token, snapshot width defaults and cap, `/healthz`.
- `-version` flag.
