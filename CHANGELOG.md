# Changelog

All notable changes to [anacrolix/confluence](https://github.com/anacrolix/confluence) are documented in this file.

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
