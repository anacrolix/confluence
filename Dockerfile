FROM docker.io/library/golang:1.27-trixie AS builder

WORKDIR /go/src/confluence/

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /confluence .


FROM docker.io/library/debian:trixie-slim

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder /confluence /usr/local/bin/confluence

# confluence keeps its sqlite databases in the working directory.
WORKDIR /data
VOLUME /data

# HTTP API, and the BitTorrent listen port (TCP and uTP).
EXPOSE 8080 42069/tcp 42069/udp

ENTRYPOINT [ "confluence" ]
# The default HTTP address is localhost:8080, which isn't reachable from outside the container.
CMD [ "-addr=:8080" ]
