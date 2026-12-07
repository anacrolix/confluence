confluence
==========

Confluence is a torrent client as a HTTP service. This allows for easy use from other processes, languages, and machines, due to the ubiquity of HTTP. It makes use of [anacrolix/torrent](https://github.com/anacrolix/torrent)'s [download-on-demand](https://godoc.org/github.com/anacrolix/torrent#Torrent.NewReader) torrenting, and [custom data backend](https://godoc.org/github.com/anacrolix/torrent/storage#ClientImpl) features to store data in a cache. You can then utilize the BitTorrent network with sensible defaults as though it were just regular HTTP.

Installation
============

## Binary
```
go install github.com/anacrolix/confluence@latest
```

## Docker
Images are published to the GitHub Container Registry for `linux/amd64` and `linux/arm64`. `latest` is the newest release, and `master` follows the master branch.
```
docker run -p 8080:8080 -p 42069:42069 -p 42069:42069/udp -v confluence:/data ghcr.io/anacrolix/confluence
```
The container listens for HTTP on `:8080` and keeps its databases in `/data`. Arguments after the image name replace the default `-addr=:8080`, so pass it again along with any other flags.

## Module
```
go get github.com/anacrolix/confluence
```

## Android

See https://github.com/arranlomas/Android-Confluence-Wrapper and https://github.com/arranlomas/confluence.

Usage
=====

```
$ godo github.com/anacrolix/confluence -h
Usage:
  confluence [OPTIONS...]
Options:
  -addr                    (string)          HTTP listen address (Default: localhost:8080)
  -cacheCapacity           (tagflag.Bytes)   Data cache capacity (Default: 11 GB)
  -collectCamouflageData   (bool)
  -debugOnMain             (bool)            Expose default serve mux /debug/ endpoints over http
  -dht                     (bool)            Default: true
  -disableTrackers         (bool)            Disables all trackers
  -fileDir                 (string)          File-based storage directory, overrides piece storage
  -implicitTracker         ([]string)        Trackers to be used for all torrents
  -overrideTrackers        (bool)            Only use implied trackers
  -pex                     (bool)            Default: true
  -publicIp4               (net.IP)          Public IPv4 address
  -publicIp6               (net.IP)          Public IPv6 address
  -seed                    (bool)            Seed data
  -sqliteStorage           (*string)
  -tcpPeers                (bool)            Allow TCP peers (Default: true)
  -torrentGrace            (time.Duration)   How long to wait to drop a torrent after its last request (Default: 1m0s)
  -uPnPPortForwarding      (bool)            Port forward via UPnP
  -unlimitedCache          (bool)            Don't limit cache capacity
  -utpPeers                (bool)            Allow uTP peers (Default: true)
  -version                 (bool)            Print version information and exit
```

Confluence will announce itself to DHT, and wait for HTTP activity. Torrents are added to the client as needed. Without an active request on a torrent, it is kicked from the client after the torrent grace period. Its data however may remain in the cache for future uses of that torrent.

IP blocklist
============

Confluence refuses peers in an IP blocklist if it finds a file named `packed-blocklist` in its working directory at startup. If there's no such file, it logs `open packed-blocklist: no such file or directory` and runs without a blocklist. That message is harmless.

The file is in the packed format of anacrolix/torrent's [iplist](https://pkg.go.dev/github.com/anacrolix/torrent/iplist) package. It is memory-mapped, so even large lists cost little memory. To make one, get a blocklist in the [P2P plaintext format](https://en.wikipedia.org/wiki/PeerGuardian#P2P_plaintext_format), such as those from [iblocklist.com](https://www.iblocklist.com/lists), with lines like:

```
Some Org:1.2.3.0-1.2.3.255
```

Then convert it with the [pack-blocklist](https://github.com/anacrolix/torrent/tree/master/iplist/cmd/pack-blocklist) command, which reads the plaintext list on stdin and writes the packed list to stdout:

```
go install github.com/anacrolix/torrent/iplist/cmd/pack-blocklist@latest
pack-blocklist < list.p2p > packed-blocklist
```

The ranges must be sorted by their first address, because lookups use a binary search, and pack-blocklist doesn't sort them. If your list isn't sorted, or comes gzipped, this sorts it on the way through (descriptions may contain colons, so the address is taken after the last one):

```
gunzip -c list.p2p.gz |
  awk -F: '/^[^#]/ && NF { split($NF, r, "-"); print r[1] "\t" $0 }' |
  sort -t "$(printf '\t')" -k1,1V |
  cut -f2- |
  pack-blocklist > packed-blocklist
```

Only IPv4 ranges are supported in the plaintext format. A range nested inside a larger one can hide the rest of the larger range from lookups, so lists without overlapping ranges work best.

Routes
======

There are several routes to interact with torrents:

- `GET /data?ih=<infohash in hex>&path=<display path of file declared in torrent info>&filename=<file name of the data, optional>`,
  
  or `GET /data/infohash/<infohash in hex>/<display path of file declared in torrent info>`: 
  
  Responds with file or whole-torrent data, depending on presence of file name argument. 
  Note that this handler supports HTTP range requests for bytes. Response blocks until the data is available.
- `GET /status`. This fetches the textual status info page per anacrolix/torrent.Client.WriteStatus. Very useful for debugging.
- `GET /info?ih=<infohash in hex>`. This returns the info bytes for the matching torrent. It's useful if the caller needs to know about the torrent, such as what files it contains. It will block until the info is available. The response is the full bencoded info dictionary per [BEP 3](http://www.bittorrent.org/beps/bep_0003.html).
- `/events?ih=<infohash in hex>`. This is a websocket that emits frames with [confluence.Event] encoded as JSON for the torrent. The PieceChanged field for instance is set if the given piece changed [state](https://godoc.org/github.com/anacrolix/torrent#PieceState) within the torrent.
- `GET /fileState?ih=<infohash in hex>&path=<display path of file declared in torrent info>`. Returns [file state](https://godoc.org/github.com/anacrolix/torrent#File.State) encoded as JSON.
- `POST /metainfo?ih=<infohash in hex>`. The request body is a bencoded metainfo, as typically appears in a `.torrent` file. The trackers and info bytes are applied to the torrent matching the info hash provided in the query. No fields in the metainfo are mandatory.
- `GET /metainfo?ih=<infohash in hex>`. returns a .torrent file containing the hash info.

Wherever a `?ih=<infohash>` query parameter is expected, it can also be substituted by a `?magnet=<magnet URI>` parameter instead.

## Example
Running the following command from a shell will launch VLC and start playing the Sintel movie stream from its public torrent.
```
vlc 'http://localhost:8080/data?magnet=magnet:?xt=urn:btih:08ada5a7a6183aae1e09d831df6748d566095a10&path=Sintel.mp4'
```
