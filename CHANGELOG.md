# Changelog

All notable changes to [anacrolix/confluence](https://github.com/anacrolix/confluence) are documented in this file.

## [v1.18.0] - 2026-12-09

Adds a `-version` flag, publishes Docker images to GHCR again, and updates to anacrolix/torrent
v1.65.0, which requires Go 1.27.4 and carries its security fixes since v1.64.0.

**Security:**

- Update anacrolix/torrent to [v1.65.0](https://github.com/anacrolix/torrent/blob/v1.65.0/CHANGELOG.md),
  which pulls pion/dtls/v3 v3.1.16 (GO-2026-6165) and pion/stun/v3 v3.1.7 (GO-2026-6163), and
  hardens torrent against crafted torrents and peers, including a remotely triggerable panic in
  v1.64.0's bencode decoder (`610c5de`, `186f5ee`)
- Update github.com/arl/statsviz to v0.8.2, so the gorilla/websocket it pulls in is v1.5.3 rather
  than v1.5.0, which is affected by GO-2026-6278 (`d78d515`)

**Behaviour changes:**

- Requires Go 1.27.4, from anacrolix/torrent v1.65.0 (`610c5de`)

Changes:

- Add `-version`, which prints the module version (or, for a build from a checkout, the VCS
  pseudo-version and commit time) and the Go version, then exits (#57, `b21a902`, fixes #21)
- `-h` shows the default of every bool option, such as `-seed (Default: false)` and
  `-tcpPeers (Default: true)`, via a tagflag update (#56, `5815849`, fixes #39)
- Docker images are published to GHCR again, from pushes to `master` and `v*` tags. The old
  workflow was invalid and never ran (#55, `ae3ee8b`, #60, `166b7b9`, fixes #40)
- README documents the `packed-blocklist` file and how to make one with `pack-blocklist`
  (#58, `bd83ac7`, fixes #28)

## [v1.17.0] - 2026-12-02

Builds against current anacrolix/torrent again, with request cancellation going through the torrent
reader itself.

**Behaviour changes:**

- Requires Go 1.26, from anacrolix/torrent v1.62.0 (`7fdd26e`)

Changes:

- Update to anacrolix/torrent v1.62.0 and missinggo/v2 v2.12.0; the previous pins no longer compiled
  together. OpenTelemetry and Honeycomb dependencies are updated to match (`7fdd26e`)
- File responses stop reading when the HTTP client goes away by setting the request context on the
  `torrent.Reader`, instead of wrapping it in `missinggo.ContextedReader` (`a8264f2`)

## [v1.16.0] - 2024-07-12

Changes:

- Update to the anacrolix/torrent storage API whose `OpenTorrent` takes a `context.Context`
  (`b0799bf`)
- Bump golang.org/x/net to v0.23.0 (#48, `20ac397`)

## [v1.15.0] - 2024-02-08

Changes:

- `Handler.MetainfoStorageInterface` lets callers bring their own metainfo storage through the new
  `MetainfoStorage` interface; it takes precedence over `MetainfoStorage` and `MetainfoCacheDir`
  (`1f316eb`)
- Upgrade the Honeycomb OpenTelemetry dependency (`e93363c`)
- Bump golang.org/x/crypto to v0.17.0 (`beaff3d`)
- CI builds with Go 1.20 (`dbdb1c1`)

## [v1.14.0] - 2023-11-30

**Behaviour changes:**

- Requires Go 1.20, needed by go-llsqlite/adapter (`c5ba036`)

Changes:

- Fix a panic in the file state handler when the torrent's info isn't ready yet (`9f16b3b`)
- Treat `squirrel.ErrNotFound` from the metainfo cache as a miss, and load metainfos with a buffer
  (`2cb6ceb`, `b7e6df5`)
- Drop the direct dependency on missinggo v1 (`90f7599`)
- Update anacrolix/torrent and anacrolix/squirrel, and bump go-libutp to v1.3.1 (#43, `7247414`) and
  grpc to v1.53.0 (#42, `10e015c`). Thanks to @saghen for #43

## [v1.13.1] - 2023-11-30

A patch on v1.13.0, separate from v1.14.0.

Changes:

- Fix the build with Go 1.21 (`2ee5773`)

## [v1.13.0] - 2023-05-07

Changes:

- Add Honeycomb OpenTelemetry tracing to the main HTTP server; failing to configure it is not fatal
  (`ab1e3c9`, `f49dc4b`)
- Uploads take their paths from the `Content-Disposition` filename, and accept a
  `strip-top-directory` parameter (`81d9d70`, `037ca69`)
- `POST` to the metainfo route no longer requires a query (`a3605d4`)
- Fix failing to use the cached metainfo after the squirrel blob is flushed (`3a17413`)
- BEP 44 lookup misses log at debug level (`e754188`)
- Update to anacrolix/tagflag v1.4.0, and update dht and torrent (`286afdc`, `2a2fcd6`)
- Bump golang.org/x/net to v0.7.0 and pion/dtls to v2.2.4 (`e328852`, #37)
- CI: replace CircleCI with a GitHub Actions workflow (`3f1a710`, `dab8334`)

## [v1.12.0] - 2022-08-17

Changes:

- Add an upload handler that creates a torrent with the new piece length algorithm and imports the
  data into the client's storage (`81cad20`, `c8afc15`, `7e2f250`, `f063a3b`)
- Add a path-based data handler route (#34, `17e0dd8`)
- Add health HTTP endpoints (`f730f81`)
- Detect public IPs automatically when they aren't given by flags (`3c7a0c4`)
- Add `Handler.Logger` (`edc99e1`)
- Use generic pubsub, and update anacrolix/torrent and pion dependencies (`48b4045`, `98656b3`,
  `e37fdb5`)

## [v1.11.0] - 2021-12-13

Changes:

- Add a flag to expire torrents (`0230cd9`)
- Include the given salt in BEP 44 gets (`c39925b`)
- Use `Torrent.MergeSpec`, and pull the uTP UDP processing performance fix (`0e8f7aa`, `95280b3`)
- Camouflage analysis uses zombiezen sqlite (`0b8934a`)
- Update to tagged anacrolix/dht and current anacrolix/torrent (`3b9a02d`, `f2d64d0`)

## [v1.10.0] - 2021-11-10

**Behaviour changes:**

- The torrent client listens on port 42069 by default, instead of 50007 (`44641fd`)

Changes:

- Add a BEP 44 route (`4f2ddbe`)
- Add a CLI flag for the torrent listen address (`a2e0290`)
- `GET /data` takes a `filename` parameter (#32, `4d7b7e2`). Thanks to @boramalper
- Pull the fix for anacrolix/dht#51 (`324b7e5`)
- CI uses Go 1.17 for the new build directives (`65005ce`)

## [v1.9.0] - 2021-09-11

Changes:

- Use anacrolix/torrent's new readahead algorithm (`9001049`)
- Metainfos can be stored in a `squirrel.Cache` (`e3062f2`, `3c14117`)
- Add a statsviz debug handler (`841bd70`)
- Docker: multi-stage Dockerfile for leaner images, and push images on release (`ce1cdbb`,
  `8176182`). Thanks to @boramalper

## [v1.8.1] - 2021-08-25

Changes:

- Update to Go 1.17 and update all dependencies (`492258b`, `e3e1fed`)
- Fix a build failure (`e79c067`)

## [v1.8.0] - 2021-07-13

Changes:

- Add sqlite direct storage and a sqlite journal mode flag, and rework sqlite storage usage
  (`74ddc93`, `110adc8`, `0600938`)
- Add support for a DHT peer store (`9040564`, `d603c83`)
- Add `-analyzePeerUploadOrder` (`2ec54ae`)
- Add the `debug-writer` module (`9cb14aa`)

## [v1.7.0] - 2020-12-14

Changes:

- Support sqlite storage capacity and schema flags (`7c01fec`)
- Ensure the metainfo exists when adding trackers to a torrent seen for the first time (#25, `d12e779`).
  Thanks to @Roliga
- Include piece hashing fixes from anacrolix/torrent (`3b1b839`)
- Add a development Dockerfile, and document usage and the `magnet` query parameter in the README
  (#22). Thanks to @pataquets

## [v1.6.1] - 2020-10-13

Changes:

- Fix a memory leak in the camouflage collector (`5b3dda3`)

## [v1.6.0] - 2020-10-13

**Behaviour changes:**

- `-impliedTracker` is renamed to `-implicitTracker`, and `-overrideTrackers` is added (`084d791`)

Changes:

- Add sqlite storage support (`30cf362`, `70e4eee`)
- Add `Handler.OnNewTorrent`, which receives the cached metainfo when there is one (`3d69cf3`,
  `084d791`)
- Add a flag for PEX (`d4fd4a3`)
- Add a peer info collector using torrent callbacks, and rework the camouflage analysis (`70b0219`,
  `8b2b93b`)
- Add a `/debug/utp` endpoint (`782db97`)
- Update dht to fix a race, and track torrent master (`ec06b5e`, `d439811`)

## [v1.5.0] - 2020-04-13

Changes:

- `/info` returns JSON when the `Accept` header asks for it (#19, `26e4168`). Thanks to
  @boramalper
- Add flags to disable TCP and uTP peers (`8313c37`)
- Pull the anacrolix/dht fix for #14 (`2786f5e`)

## [v1.4.0] - 2020-01-23

Changes:

- Update dependencies (`2330f71`)

## [v1.3.0] - 2019-10-17

**Breaking changes:** `Handler.ServeHTTP` has a pointer receiver, so use `*Handler` as the
`http.Handler`. This fixes torrents being closed suddenly (`8cfeafb`).

Changes:

- Add `Handler.MetainfoCacheDir` (`55071d7`)
- Export `Handler.PutMetainfo`, which returns an error, and `Handler.GetTorrent` (`6ddde33`,
  `bc6e29f`)
- Export `ServeTorrent`, `ServeTorrentReader` and `ServeFile` (`9938806`)
- Request state is held by methods on `Handler` instead of the request context (`2596990`)
- Handle a subscription closing without panicking (`2f36f90`)
- Update dht and torrent (`adcb1c9`)

## [v1.2.0] - 2019-09-05

Changes:

- Handlers can reference a torrent by magnet link (`96f6ffd`)
- `Handler.OnTorrentGrace` is optional (`3b07822`)
- Update to anacrolix/torrent v1.7.1 and Go 1.13 (`67d92b1`, `23b1b40`)

## [v1.1.0] - 2019-08-15

Changes:

- Export all expvars to Prometheus (`bdba99d`, `485122b`)
- Update anacrolix/torrent (`adbf2b7`)
- CI: add CircleCI config (`d18141c`)

## [v1.0.0] - 2019-04-08

First tagged release.
