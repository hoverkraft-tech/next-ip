FROM golang:1.27-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS builder
WORKDIR /src
COPY go.mod ./
COPY nextip.go ./
COPY cmd/next-ip ./cmd/next-ip
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/next-ip ./cmd/next-ip

FROM scratch
COPY --from=builder /out/next-ip /next-ip
USER 65532:65532
# A one-shot CLI exits after producing its output; it has no health endpoint.
HEALTHCHECK NONE
ENTRYPOINT ["/next-ip"]
